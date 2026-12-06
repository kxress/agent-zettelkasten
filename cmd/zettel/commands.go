package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Output goes through these so tests can read it.
var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func warnf(format string, args ...any) {
	fmt.Fprintf(stderr, "zettel: warning: "+format+"\n", args...)
}

// parseInterleaved parses flags anywhere among the arguments and returns
// the others in order.
func parseInterleaved(flags *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		args = flags.Args()
		if len(args) == 0 {
			return rest, nil
		}
		rest = append(rest, args[0])
		args = args[1:]
	}
}

// newNote is `zettel new`.
func newNote(a archive, dir string, args []string) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var title, description, file, project string
	var meta, tags repeated
	flags.StringVar(&title, "title", "", "a short statement of the note's point")
	flags.StringVar(&description, "description", "", "one line that summarizes the note")
	flags.StringVar(&description, "summary", "", "the v0.3 name of --description")
	flags.StringVar(&file, "file", "", "read the body from a UTF-8 file")
	flags.StringVar(&project, "project", "", "write to this project, or inbox")
	flags.Var(&tags, "tag", "a tag from the set, repeatable")
	flags.Var(&meta, "meta", "set a metadata key: <key>=<value>, repeatable")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	tagList, err := newTags(tags)
	if err != nil {
		return err
	}
	for i, pair := range meta {
		// Quote a redacted value, or `[REDACTED]` would read as a list.
		key, value, _ := strings.Cut(pair, "=")
		if out := clean(value); out != value {
			meta[i] = key + "='" + strings.ReplaceAll(out, "'", "''") + "'"
		}
	}
	metadata, err := metadataBlock(meta)
	if err != nil {
		return err
	}
	r, err := a.resolve(dir, project)
	if err != nil {
		return err
	}
	body, err := readBody(file)
	if err != nil {
		return err
	}
	fm := frontMatter{title: strings.TrimSpace(clean(title)), description: strings.TrimSpace(clean(description)), tags: tagList}
	fm.repo = a.noteRepoFor(r, dir)
	if metadata.text != "" {
		fm.blocks = []block{metadata}
	}
	_, long := fm.textIssues(true)
	path, err := r.scope.create(time.Now(), fm, clean(body))
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, path)
	fmt.Fprintf(stderr, "→ %s (%s)\n", r.scope.name, r.reason)
	if r.warning != "" {
		warnf("%s", r.warning)
	}
	for _, w := range long {
		warnf("%s", w.message)
	}
	if r.step == stepInbox {
		ix, _ := a.openIndex()
		suggestions, name := a.suggest(r, dir, ix)
		if ix != nil {
			ix.Close()
		}
		warnf("%s", suggestionText(r, suggestions, name))
	}
	if err := a.sync(); err != nil {
		warnf("the note is saved but not synced: %v", err)
	}
	notice(a)
	return nil
}

// noteRepoFor is the `repo` key for a note written to r's scope from dir:
// none inside the archive, or when the repository's entries or paths give
// it to another scope.
func (a archive) noteRepoFor(r resolution, dir string) string {
	natural := r
	if r.step == stepFlag {
		var err error
		if natural, err = a.resolve(dir, ""); err != nil {
			return ""
		}
		if (natural.step == stepRepo || natural.step == stepPath) && natural.scope.name != r.scope.name {
			return ""
		}
	}
	return natural.repoValue()
}

// readFirst syncs before a read, fetching at most once a minute, and warns
// when that fails.
func readFirst(a archive) {
	if err := a.syncRead(); err != nil {
		warnf("searching the local copy: %v", err)
	}
}

// parseDates reads `--date`: a local day, month or year, or a range of
// them with either end open. to is exclusive.
func parseDates(s string) (from, to time.Time, err error) {
	start, end, isRange := strings.Cut(s, "..")
	if !isRange {
		end = start
	}
	if start != "" {
		if from, _, err = parseDate(start); err != nil {
			return
		}
	}
	if end != "" {
		if _, to, err = parseDate(end); err != nil {
			return
		}
	}
	if start == "" && end == "" {
		err = fmt.Errorf("--date %q has no date", s)
	}
	return
}

func parseDate(s string) (start, end time.Time, err error) {
	for _, l := range []struct {
		layout  string
		y, m, d int
	}{{"2006-01-02", 0, 0, 1}, {"2006-01", 0, 1, 0}, {"2006", 1, 0, 0}} {
		if t, err := time.ParseInLocation(l.layout, strings.TrimSpace(s), time.Local); err == nil {
			return t, t.AddDate(l.y, l.m, l.d), nil
		}
	}
	return start, end, fmt.Errorf("--date takes 2026-12-03, 2026-12 or 2026, or a range such as 2026-12-01..2026-12-05, not %q", s)
}

// splitRepoArg splits a remote in any form from a branch after it.
func splitRepoArg(s string) (remote, branch string) {
	off := 0
	if i := strings.Index(s, "://"); i >= 0 {
		off = i + 3
	}
	if j := strings.Index(s[off:], "/"); j >= 0 {
		if k := strings.Index(s[off+j:], "@"); k >= 0 {
			at := off + j + k
			return s[:at], s[at+1:]
		}
	}
	return s, ""
}

// scopeChoice is the scopes a read covers and the line that says so.
func (a archive) scopeChoice(dir, project string, all bool) (scopes []string, line string, r resolution, err error) {
	if all && project != "" {
		return nil, "", r, errors.New("use --project or --all, not both")
	}
	if all {
		return nil, "every scope", r, nil
	}
	if r, err = a.resolve(dir, project); err != nil {
		return nil, "", r, err
	}
	if r.step == stepInbox {
		return nil, "every scope, as this folder is in no project", r, nil
	}
	return []string{r.scope.name}, r.scope.name, r, nil
}

// find is `zettel find`.
func find(a archive, dir string, args []string) error {
	flags := flag.NewFlagSet("find", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var date, linksTo, repo, project string
	var all bool
	var tags, meta repeated
	flags.StringVar(&date, "date", "", "a day, month or year, or a range with ..")
	flags.Var(&tags, "tag", "a front matter tag or hashtag, repeatable")
	flags.Var(&meta, "meta", "a metadata key, or <key>=<value>, repeatable")
	flags.StringVar(&linksTo, "links-to", "", "notes that link to this note or file")
	flags.StringVar(&repo, "repo", "", "notes from repositories this entry or pattern matches")
	flags.StringVar(&project, "project", "", "search this project, or inbox")
	flags.BoolVar(&all, "all", false, "search every scope")
	words, err := parseInterleaved(flags, args)
	if err != nil {
		return err
	}
	var f noteFilter
	if date != "" {
		if f.from, f.to, err = parseDates(date); err != nil {
			return err
		}
	}
	f.tags = tags
	for _, m := range meta {
		f.meta = append(f.meta, parseMetaRule(m))
	}
	if repo != "" {
		remote, branch := splitRepoArg(repo)
		entry := normalizeRemote(remote)
		if branch != "" {
			entry += "@" + branch
		}
		f.repo = func(value string) bool {
			r, b := parseRepo(value)
			return value != "" && matchEntry(entry, r, b) != noMatch
		}
	}
	scopes, scopeLine, _, err := a.scopeChoice(dir, project, all)
	if err != nil {
		return err
	}
	f.scopes = scopes
	readFirst(a)
	ix, err := a.openIndex()
	if err != nil {
		return err
	}
	defer ix.Close()
	if linksTo != "" {
		found, err := ix.resolve("", linksTo)
		if err != nil {
			return err
		}
		if len(found) != 1 {
			return fmt.Errorf("--links-to %q names %d files", linksTo, len(found))
		}
		f.linksTo = found[0].path
	}
	notes, err := ix.notes(f)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "archive: %s\nscope: %s\n", a.dir, scopeLine)
	q := parseQuery(words)
	if len(q.words) == 0 && len(q.phrases) == 0 {
		for _, n := range notes {
			printNote(n.path, n.noteID, n.title, n.description, "")
		}
		if len(notes) == 0 {
			fmt.Fprintln(stdout, "no notes")
		}
		return nil
	}
	fmt.Fprintf(stdout, "query: %s\n", q)
	candidates := map[int64]bool{}
	for _, n := range notes {
		candidates[n.id] = true
	}
	hits, err := ix.search(q, candidates)
	if err != nil {
		return err
	}
	for _, h := range hits {
		printNote(h.path, strings.TrimSuffix(filepath.Base(h.path), ".md"), h.title, h.description, h.snippet)
	}
	if len(hits) == 0 {
		fmt.Fprintln(stdout, "no notes")
	}
	return nil
}

func printNote(path, id, title, description, snippet string) {
	when := ""
	if t, err := parseID(id); err == nil {
		when = t.Local().Format("2006-01-02 15:04")
	}
	fmt.Fprintf(stdout, "%s  %s  %s\n", path, when, oneLine(title))
	if description != "" {
		fmt.Fprintf(stdout, "  %s\n", oneLine(description))
	}
	if snippet != "" {
		fmt.Fprintf(stdout, "  %s\n", snippet)
	}
}

// whereCmd is `zettel where`.
func whereCmd(a archive, dir string, args []string) error {
	flags := flag.NewFlagSet("where", flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	readFirst(a)
	r, err := a.resolve(dir, "")
	if err != nil {
		return err
	}
	s := r.scope
	fmt.Fprintf(stdout, "archive: %s\nscope: %s (%s), %s\n", a.dir, s.name, s.dir, r.reason)
	if r.warning != "" {
		warnf("%s", r.warning)
	}
	cfg, _ := s.loadProject()
	if len(cfg.repos) > 0 {
		fmt.Fprintf(stdout, "repos: %s\n", strings.Join(cfg.repos, ", "))
	}
	if len(cfg.paths) > 0 {
		fmt.Fprintf(stdout, "paths on this machine: %s\n", strings.Join(cfg.paths, ", "))
	}
	if latest := latestFile(filepath.Join(s.dir, "summaries", "monthly")); latest != "" {
		fmt.Fprintf(stdout, "latest monthly summary: %s\n", a.rel(latest))
	}
	ix, err := a.openIndex()
	if err != nil {
		return err
	}
	defer ix.Close()
	notes, err := ix.notes(noteFilter{scopes: []string{s.name}})
	if err != nil {
		return err
	}
	if len(notes) > 0 {
		fmt.Fprintln(stdout, "latest notes:")
		for _, n := range notes[:min(5, len(notes))] {
			printNote(n.path, n.noteID, n.title, n.description, "")
		}
	}
	fmt.Fprint(stdout, "tags, one or more per note:\n"+tagGuide())
	hashtags, err := ix.hashtagsInUse([]string{s.name})
	if err != nil {
		return err
	}
	keys, err := ix.metadataKeysInUse([]string{s.name})
	if err != nil {
		return err
	}
	printInUse("hashtags in use", "#", hashtags)
	printInUse("metadata keys in use", "", keys)
	global, _ := a.loadConfig()
	if l := global.Lint; l.Tags != nil || l.Metadata != nil || l.Links {
		fmt.Fprintln(stdout, "lint rules from zettel.toml:")
		if l.Tags != nil {
			fmt.Fprintf(stdout, "  hashtags: the tag set and %s, with nested ones\n", strings.Join(*l.Tags, ", "))
		}
		if l.Metadata != nil {
			fmt.Fprintf(stdout, "  metadata keys: %s\n", strings.Join(*l.Metadata, ", "))
		}
		if l.Links {
			fmt.Fprintln(stdout, "  links: every link names one file, and its heading or block")
		}
	}
	if r.step == stepInbox {
		suggestions, name := a.suggest(r, dir, ix)
		warnf("%s", suggestionText(r, suggestions, name))
	}
	return nil
}

func printInUse(label, prefix string, used []inUse) {
	if len(used) == 0 {
		return
	}
	slices.SortStableFunc(used, func(a, b inUse) int { return b.count - a.count })
	var parts []string
	for _, u := range used[:min(30, len(used))] {
		parts = append(parts, fmt.Sprintf("%s%s (%d)", prefix, u.name, u.count))
	}
	fmt.Fprintf(stdout, "%s: %s\n", label, strings.Join(parts, ", "))
}

// latestFile is the last Markdown file under dir by path, as summary paths
// sort by date.
func latestFile(dir string) string {
	latest := ""
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".md") && p > latest {
			latest = p
		}
		return nil
	})
	return latest
}

// fileCmd is `zettel file <scope> [<repo> | @<branch> | <path>]`.
func fileCmd(a archive, dir string, args []string) error {
	flags := flag.NewFlagSet("file", flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() < 1 || flags.NArg() > 2 {
		return errors.New("usage: zettel file <project> [<repo> | @<branch> | <path>]")
	}
	name, source := flags.Arg(0), flags.Arg(1)

	// The entry, and which file it goes to.
	key, entry := "repos", ""
	switch {
	case source == "" || strings.HasPrefix(source, "@"):
		facts := readRepo(dir)
		switch {
		case facts != nil && len(facts.remotes) > 0:
			entry = facts.remotes[0]
			if source != "" {
				entry += source
			}
		case source != "":
			return fmt.Errorf("%s is not in a repository with a remote, so %s names no branch of one", dir, source)
		case facts != nil:
			key, entry = "paths", facts.main
		default:
			key, entry = "paths", dir
		}
	default:
		if info, err := os.Stat(source); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(source)
			key, entry = "paths", abs
			if facts := readRepo(abs); facts != nil {
				entry = facts.main
			}
		} else {
			remote, branch := splitRepoArg(source)
			entry = normalizeRemote(remote)
			if branch != "" {
				entry += "@" + branch
			}
		}
	}
	if key == "paths" {
		entry = filepath.Clean(entry)
	}

	var target scope
	if name == inbox {
		target = a.scope(inbox)
	} else {
		var warning string
		var err error
		if target, warning, err = a.createProject(name); err != nil {
			return err
		}
		if warning != "" {
			warnf("%s", warning)
		}
	}
	file := sharedConfig
	if key == "paths" {
		file = localConfig
	}
	scopes, _, err := a.scopes()
	if err != nil {
		return err
	}
	for _, s := range scopes {
		cfg, _ := s.loadProject()
		list := cfg.repos
		if key == "paths" {
			list = cfg.paths
		}
		has := slices.ContainsFunc(list, func(e string) bool { return sameEntry(key, e, entry) })
		switch {
		case s.name == target.name && !has:
			if err := writeEntries(filepath.Join(s.dir, file), key, append(list, entry)); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "added %s to %s/%s\n", entry, s.name, file)
		case s.name == target.name:
			fmt.Fprintf(stdout, "%s/%s already lists %s\n", s.name, file, entry)
		case has:
			kept := slices.DeleteFunc(slices.Clone(list), func(e string) bool { return sameEntry(key, e, entry) })
			if err := writeEntries(filepath.Join(s.dir, file), key, kept); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "removed %s from %s/%s\n", entry, s.name, file)
		}
	}
	if _, err := os.Stat(target.dir); err != nil && name == inbox {
		os.MkdirAll(target.dir, 0o755)
	}
	inboxNotes := a.inboxZettels()
	moved, msgs, err := a.fileInbox(inboxNotes)
	for _, m := range msgs {
		warnf("%s", m)
	}
	if err != nil {
		return err
	}
	for i, p := range moved {
		if p != inboxNotes[i] {
			fmt.Fprintf(stdout, "moved %s to %s\n", inboxNotes[i], p)
		}
	}
	if err := a.sync(); err != nil {
		warnf("filed but not synced: %v", err)
	}
	return nil
}

func sameEntry(key, a, b string) bool {
	if key == "paths" {
		return comparablePath(a) == comparablePath(b)
	}
	return a == b
}
