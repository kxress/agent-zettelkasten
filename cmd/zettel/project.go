package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// The two project config files of a scope.
const (
	sharedConfig = "project.toml"       // tracked: repos
	localConfig  = "project.local.toml" // untracked: paths
)

// projectConfig is what a scope's config files map to it.
type projectConfig struct {
	repos []string // normalized remotes, each optionally with @<branch>
	paths []string // folders, as written
}

// loadProject reads a scope's config files. Duplicates are dropped; keys in
// the wrong file and unknown keys are reported, and ignored.
func (s scope) loadProject() (projectConfig, []string) {
	var cfg projectConfig
	var problems []string
	read := func(file, want string) []string {
		var raw map[string]any
		_, err := toml.DecodeFile(filepath.Join(s.dir, file), &raw)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		rel := s.name + "/" + file
		if err != nil {
			problems = append(problems, rel+": "+err.Error())
			return nil
		}
		var out []string
		for key, value := range raw {
			switch {
			case key == want:
				list, ok := value.([]any)
				if !ok {
					problems = append(problems, fmt.Sprintf("%s: `%s` must be a list of strings", rel, key))
					continue
				}
				for _, v := range list {
					if str, ok := v.(string); ok && strings.TrimSpace(str) != "" {
						out = append(out, strings.TrimSpace(str))
					} else {
						problems = append(problems, fmt.Sprintf("%s: `%s` must be a list of strings", rel, key))
					}
				}
			case key == "repos" || key == "paths":
				other := sharedConfig
				if file == sharedConfig {
					other = localConfig
				}
				problems = append(problems, fmt.Sprintf("%s: `%s` belongs in %s and is ignored here", rel, key, other))
			default:
				problems = append(problems, fmt.Sprintf("%s: unknown key `%s`", rel, key))
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	cfg.repos = read(sharedConfig, "repos")
	cfg.paths = read(localConfig, "paths")
	return cfg, problems
}

// writeEntries writes one list, one entry per line, sorted and without
// duplicates, so the union merge of two machines' additions stays valid.
// An empty list still writes the file, which marks a new project.
func writeEntries(file, key string, entries []string) error {
	entries = slices.Clone(entries)
	slices.Sort(entries)
	entries = slices.Compact(entries)
	var b strings.Builder
	b.WriteString(key + " = [\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "  %s,\n", tomlString(e))
	}
	b.WriteString("]\n")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(b.String()), 0o644)
}

func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// entryKind ranks how an entry matched, best first; resolution takes the
// first kind that any entry matches.
type entryKind int

const (
	branchEntry entryKind = iota
	exactEntry
	patternEntry
	noMatch
)

// globPattern turns `*` into "anything but /"; nothing else is special.
func globPattern(glob string) *regexp.Regexp {
	parts := strings.Split(glob, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("^" + strings.Join(parts, "[^/]*") + "$")
}

func globMatch(glob, s string) bool {
	if !strings.Contains(glob, "*") {
		return glob == s
	}
	return globPattern(glob).MatchString(s)
}

// matchEntry reports how a `repos` entry matches a normalized remote on a
// branch ("" when detached or unknown). A host compares without case.
func matchEntry(entry, remote, branch string) entryKind {
	entryRemote, entryBranch, hasBranch := strings.Cut(entry, "@")
	if h, p, ok := strings.Cut(entryRemote, "/"); ok {
		entryRemote = strings.ToLower(h) + "/" + p
	}
	if !globMatch(entryRemote, remote) {
		return noMatch
	}
	switch {
	case hasBranch:
		if branch != "" && globMatch(entryBranch, branch) {
			return branchEntry
		}
		return noMatch
	case strings.Contains(entryRemote, "*"):
		return patternEntry
	default:
		return exactEntry
	}
}

// repoFacts is what resolution needs from a Git repository.
type repoFacts struct {
	main    string   // main location: the parent of the common directory, or a bare repository's own
	top     string   // the worktree's top level; "" in a bare repository
	branch  string   // "" when detached
	remotes []string // normalized, origin first
}

// readRepo learns the facts of the repository containing dir from one
// `git rev-parse` and one `git config`, or returns nil outside a repository.
func readRepo(dir string) *repoFacts {
	args := []string{"rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir", "--is-bare-repository", "--show-toplevel"}
	out, err := runGit(dir, args...)
	if err != nil { // --show-toplevel fails inside a bare repository
		if out, err = runGit(dir, args[:len(args)-1]...); err != nil {
			return nil
		}
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(out, "\r\n", "\n")), "\n")
	if len(lines) < 3 {
		return nil
	}
	f := &repoFacts{}
	// core.bare comes from the common config, so a bare repository's
	// worktree, which is not bare itself, still has it.
	config, _ := runGit(dir, "config", "--get-regexp", `^(remote\..*\.url|core\.bare)$`)
	bare := lines[2] == "true"
	for _, line := range strings.Split(strings.ReplaceAll(config, "\r\n", "\n"), "\n") {
		if key, value, _ := strings.Cut(strings.TrimSpace(line), " "); strings.EqualFold(key, "core.bare") {
			bare = strings.EqualFold(value, "true")
		}
	}
	common := filepath.Clean(filepath.FromSlash(lines[1]))
	if bare {
		f.main = common
	} else {
		f.main = filepath.Dir(common)
	}
	if len(lines) > 3 {
		f.top = filepath.Clean(filepath.FromSlash(lines[3]))
	}
	// HEAD is read directly, so an unborn branch has its name too.
	if head, err := os.ReadFile(filepath.Join(filepath.FromSlash(lines[0]), "HEAD")); err == nil {
		if ref, ok := strings.CutPrefix(strings.TrimSpace(string(head)), "ref: refs/heads/"); ok {
			f.branch = ref
		}
	}
	f.remotes = remoteList(config)
	return f
}

// remoteList reads `remote.<name>.url <url>` lines into normalized
// remotes, origin first, without duplicates.
func remoteList(config string) []string {
	var origin, others []string
	for _, line := range strings.Split(strings.ReplaceAll(config, "\r\n", "\n"), "\n") {
		key, url, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		r := normalizeRemote(url)
		if key == "remote.origin.url" {
			origin = append(origin, r)
		} else {
			others = append(others, r)
		}
	}
	var out []string
	for _, r := range append(origin, others...) {
		if r != "" && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// samePathCase reports whether the platform compares paths with case.
var samePathCase = runtime.GOOS != "windows" && runtime.GOOS != "darwin"

// comparablePath is a path made absolute and clean, with `~` expanded and
// symlinks resolved, folded where the file system ignores case.
func comparablePath(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[1:])
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	p = filepath.Clean(p)
	if !samePathCase {
		p = strings.ToLower(p)
	}
	return p
}

// within reports whether p is dir or inside it; both comparable.
func within(p, dir string) bool {
	if p == dir {
		return true
	}
	sep := string(filepath.Separator)
	return strings.HasPrefix(p, strings.TrimSuffix(dir, sep)+sep)
}

// Resolution steps, in order.
const (
	stepFlag = iota + 1
	stepArchive
	stepRepo
	stepPath
	stepInbox
)

// resolution is where a command run in a directory puts or looks for notes.
type resolution struct {
	scope   scope
	step    int
	reason  string // why, for `→ <scope> (<reason>)`
	warning string // several scopes matched at one step
	repo    *repoFacts
	remote  string // the remote that matched, else the first; "" without remotes
}

// repoValue is the `repo` key for a note: the matched remote, else origin,
// else the first remote, with the branch.
func (r resolution) repoValue() string {
	if r.repo == nil {
		return ""
	}
	return repoValue(r.remote, r.repo.branch)
}

// resolve finds the scope for a command run in dir, per the design's order.
// Only an unknown --project is an error.
func (a archive) resolve(dir, project string) (resolution, error) {
	scopes, _, err := a.scopes()
	if err != nil {
		return resolution{}, err
	}
	if project != "" {
		for _, s := range scopes {
			if s.name == project {
				return resolution{scope: s, step: stepFlag, reason: "--project"}, nil
			}
		}
		return resolution{}, unknownProject(project, scopes)
	}

	cwd := comparablePath(dir)
	if root := comparablePath(a.dir); within(cwd, root) {
		rel, _ := filepath.Rel(root, cwd)
		first := strings.Split(rel, string(filepath.Separator))[0]
		for _, s := range scopes {
			if s.name == first || (!samePathCase && strings.EqualFold(s.name, first)) {
				return resolution{scope: s, step: stepArchive, reason: "inside its folder"}, nil
			}
		}
		return resolution{scope: a.scope(inbox), step: stepArchive, reason: "inside the archive"}, nil
	}

	configs := map[string]projectConfig{}
	for _, s := range scopes {
		configs[s.name], _ = s.loadProject()
	}
	facts := readRepo(dir)
	r := resolution{repo: facts}
	if facts != nil && len(facts.remotes) > 0 {
		r.remote = facts.remotes[0]
		type hit struct {
			scope, entry, remote string
		}
		best := noMatch
		var hits []hit
		for _, s := range scopes {
			for _, entry := range configs[s.name].repos {
				for _, remote := range facts.remotes {
					kind := matchEntry(entry, remote, facts.branch)
					if kind < best {
						best, hits = kind, nil
					}
					if kind == best && kind != noMatch {
						hits = append(hits, hit{s.name, entry, remote})
					}
				}
			}
		}
		if len(hits) > 0 {
			names := uniqueNames(len(hits), func(i int) string { return hits[i].scope })
			if len(names) > 1 {
				r.scope, r.step = a.scope(inbox), stepRepo
				r.warning = fmt.Sprintf("%s is claimed by %s; the note is in the inbox", hits[0].remote, joinNames(names))
				return r, nil
			}
			h := hits[0]
			r.scope, r.step, r.remote = a.scope(h.scope), stepRepo, h.remote
			r.reason = fmt.Sprintf("%s matches %s", repoValue(h.remote, facts.branch), h.entry)
			if h.scope == inbox {
				r.reason = fmt.Sprintf("%s is kept in the inbox", h.entry)
			}
			return r, nil
		}
	}

	// Paths: the deepest that contains the main location or the directory.
	var subjects []string
	subjects = append(subjects, cwd)
	if facts != nil {
		subjects = append(subjects, comparablePath(facts.main))
	}
	deepest := -1
	var names []string
	var matched string
	for _, s := range scopes {
		for _, p := range configs[s.name].paths {
			cp := comparablePath(p)
			if !slices.ContainsFunc(subjects, func(subject string) bool { return within(subject, cp) }) {
				continue
			}
			switch depth := len(cp); {
			case depth > deepest:
				deepest, names, matched = depth, []string{s.name}, p
			case depth == deepest && !slices.Contains(names, s.name):
				names = append(names, s.name)
			}
		}
	}
	switch {
	case len(names) == 1:
		r.scope, r.step, r.reason = a.scope(names[0]), stepPath, "inside "+matched
		return r, nil
	case len(names) > 1:
		r.scope, r.step = a.scope(inbox), stepPath
		r.warning = fmt.Sprintf("%s is claimed by %s; the note is in the inbox", matched, joinNames(names))
		return r, nil
	}
	r.scope, r.step, r.reason = a.scope(inbox), stepInbox, "in no project"
	return r, nil
}

func uniqueNames(n int, name func(int) string) []string {
	var out []string
	for i := range n {
		if !slices.Contains(out, name(i)) {
			out = append(out, name(i))
		}
	}
	slices.Sort(out)
	return out
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// unknownProject is the error for a --project naming no scope, with the
// closest names.
func unknownProject(name string, scopes []scope) error {
	var names []string
	for _, s := range scopes {
		names = append(names, s.name)
	}
	close := closestNames(name, names, 3)
	if len(close) == 0 {
		return fmt.Errorf("no project %q; `zettel file %s` creates it", name, name)
	}
	return fmt.Errorf("no project %q; did you mean %s?", name, joinOr(close))
}

func joinOr(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// closestNames lists up to n names by edit distance, then name, keeping
// those within half the name's length or sharing a prefix with it.
func closestNames(name string, names []string, n int) []string {
	type scored struct {
		name string
		d    int
	}
	var all []scored
	for _, other := range names {
		d := editDistance(name, other)
		if d <= max(2, len(name)/2) || strings.HasPrefix(other, name) || strings.HasPrefix(name, other) {
			all = append(all, scored{other, d})
		}
	}
	slices.SortFunc(all, func(x, y scored) int {
		if x.d != y.d {
			return x.d - y.d
		}
		return strings.Compare(x.name, y.name)
	})
	var out []string
	for _, s := range all[:min(n, len(all))] {
		out = append(out, s.name)
	}
	return out
}

// likelyTypo names an existing project within two edits of, or a prefix
// of or prefixed by, a new name.
func likelyTypo(name string, scopes []scope) string {
	for _, s := range scopes {
		if s.name == inbox || s.name == name {
			continue
		}
		if editDistance(name, s.name) <= 2 || strings.HasPrefix(s.name, name) || strings.HasPrefix(name, s.name) {
			return s.name
		}
	}
	return ""
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// createProject makes a project folder with an empty project.toml, and
// returns a warning naming a likely intended project. Only `file` calls it.
func (a archive) createProject(name string) (scope, string, error) {
	if err := validProject(name); err != nil {
		return scope{}, "", err
	}
	scopes, _, err := a.scopes()
	if err != nil {
		return scope{}, "", err
	}
	s := a.scope(name)
	if _, err := os.Stat(s.dir); err == nil {
		return s, "", nil
	}
	if err := writeEntries(filepath.Join(s.dir, sharedConfig), "repos", nil); err != nil {
		return scope{}, "", err
	}
	warning := ""
	if other := likelyTypo(name, scopes); other != "" {
		warning = fmt.Sprintf("created project %s; did you mean the existing %s?", name, other)
	}
	return s, warning, nil
}

// suggestion is a candidate project for an unmapped repository or folder.
type suggestion struct {
	project, why string
}

// suggest lists up to three candidate projects for a resolution that fell
// to the inbox at the last step, best first, and the name for a new one.
func (a archive) suggest(r resolution, dir string, ix *index) ([]suggestion, string) {
	if r.step != stepInbox {
		return nil, ""
	}
	scopes, _, _ := a.scopes()
	configs := map[string]projectConfig{}
	for _, s := range scopes {
		configs[s.name], _ = s.loadProject()
	}
	var out []suggestion
	add := func(project, why string) {
		if project == inbox || len(out) >= 3 || slices.ContainsFunc(out, func(s suggestion) bool { return s.project == project }) {
			return
		}
		out = append(out, suggestion{project, why})
	}
	if r.repo == nil {
		return nil, newProjectName(filepath.Base(dir))
	}

	// 1. Projects already holding notes from this repository.
	if ix != nil {
		for _, remote := range r.repo.remotes {
			rows, err := ix.counts(`SELECT scope, count(*) FROM files WHERE kind = 'zettel' AND repo = ? AND scope != ?
				GROUP BY scope ORDER BY count(*) DESC, scope`, remote, inbox)
			if err != nil {
				continue
			}
			for _, row := range rows {
				add(row.name, fmt.Sprintf("holds %d of its notes", row.count))
			}
		}
	}

	// 2. Projects of sibling repositories, from their .git/config files.
	parent := filepath.Dir(r.repo.main)
	if entries, err := os.ReadDir(parent); err == nil {
		self := comparablePath(r.repo.main)
		for _, e := range entries {
			sibling := filepath.Join(parent, e.Name())
			if !e.IsDir() || comparablePath(sibling) == self {
				continue
			}
			if project := siblingProject(sibling, scopes, configs); project != "" {
				add(project, fmt.Sprintf("sibling %s is in it", e.Name()))
			}
		}
	}

	// 3. Projects with an entry of the same host and owner sharing a word.
	if len(r.repo.remotes) > 0 {
		owner, name := ownerAndName(r.repo.remotes[0])
		words := nameWords(name)
		for _, s := range scopes {
			for _, entry := range configs[s.name].repos {
				entryRemote, _, _ := strings.Cut(entry, "@")
				o, n := ownerAndName(entryRemote)
				if o == "" || !strings.EqualFold(o, owner) {
					continue
				}
				if w := sharedWord(words, nameWords(n)); w != "" {
					add(s.name, fmt.Sprintf("same owner, shares %q", w))
					break
				}
			}
		}
	}

	base := filepath.Base(r.repo.main)
	if len(r.repo.remotes) > 0 {
		_, base = ownerAndName(r.repo.remotes[0])
	}
	return out, newProjectName(base)
}

// siblingProject resolves a sibling folder by its remotes or its path,
// reading its .git/config without running Git.
func siblingProject(dir string, scopes []scope, configs map[string]projectConfig) string {
	f, err := os.Open(filepath.Join(dir, ".git", "config"))
	if err != nil {
		return ""
	}
	defer f.Close()
	var lines []string
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && strings.HasPrefix(section, `[remote "`) && strings.TrimSpace(key) == "url" {
			name := strings.TrimSuffix(strings.TrimPrefix(section, `[remote "`), `"]`)
			lines = append(lines, "remote."+name+".url "+strings.TrimSpace(value))
		}
	}
	remotes := remoteList(strings.Join(lines, "\n"))
	best, bestKind := "", noMatch
	for _, s := range scopes {
		for _, entry := range configs[s.name].repos {
			for _, remote := range remotes {
				if kind := matchEntry(entry, remote, ""); kind < bestKind {
					best, bestKind = s.name, kind
				}
			}
		}
	}
	if best != "" {
		return best
	}
	path := comparablePath(dir)
	for _, s := range scopes {
		for _, p := range configs[s.name].paths {
			if within(path, comparablePath(p)) {
				return s.name
			}
		}
	}
	return ""
}

// ownerAndName splits `host/owner/.../name` into `host/owner/...` and name.
func ownerAndName(remote string) (string, string) {
	i := strings.LastIndex(remote, "/")
	if i < 0 {
		return "", remote
	}
	return remote[:i], remote[i+1:]
}

func nameWords(name string) []string {
	return strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == '-' || r == '_' || r == '.' })
}

func sharedWord(a, b []string) string {
	for _, w := range a {
		if slices.Contains(b, w) {
			return w
		}
	}
	return ""
}

// newProjectName lowercases a name into the allowed characters.
func newProjectName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	out := strings.TrimLeft(b.String(), "._-")
	if validProject(out) != nil {
		return "project"
	}
	return out
}

// suggestionText is the warning `new` and `where` print at step 5.
func suggestionText(r resolution, suggestions []suggestion, name string) string {
	subject := "this folder"
	if r.repo != nil && len(r.repo.remotes) > 0 {
		subject = r.repo.remotes[0]
	} else if r.repo != nil {
		subject = r.repo.main
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s is in no project", subject)
	if len(suggestions) > 0 {
		var parts []string
		for _, s := range suggestions {
			parts = append(parts, fmt.Sprintf("%s (%s)", s.project, s.why))
		}
		fmt.Fprintf(&b, "\n  likely: %s", strings.Join(parts, ", "))
		name = suggestions[0].project
	}
	fmt.Fprintf(&b, "\n  file it: zettel file %s", name)
	return b.String()
}
