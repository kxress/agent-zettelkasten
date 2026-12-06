package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ignored lists what stays on one machine: a project's paths.
const ignored = "*/" + localConfig + "\n"

// fetchFresh is how old a fetch can be before a read fetches again.
const fetchFresh = time.Minute

// ensureSetup adds the `.gitattributes` and `.gitignore` lines the archive
// needs, keeping every line already there.
func (a archive) ensureSetup() error {
	for _, f := range []struct{ name, lines string }{{".gitattributes", attributes}, {".gitignore", ignored}} {
		if err := addLines(filepath.Join(a.dir, f.name), f.lines); err != nil {
			return err
		}
	}
	return nil
}

// settingsProblems reports Git settings lines that the next sync adds.
func (a archive) settingsProblems() []string {
	var out []string
	if _, err := os.Stat(a.gitDir); err != nil {
		return nil // the first commit sets Git up
	}
	for _, f := range []struct{ name, lines string }{{".gitattributes", attributes}, {".gitignore", ignored}} {
		if missing, _, _ := missingLines(filepath.Join(a.dir, f.name), f.lines); len(missing) > 0 {
			out = append(out, fmt.Sprintf("%s: missing %s; the next sync adds it", f.name, strings.Join(missing, ", ")))
		}
	}
	return out
}

// missingLines lists the lines a file lacks, and returns its text with LF.
func missingLines(path, lines string) ([]string, string, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, "", err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	have := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var missing []string
	for _, l := range strings.Split(strings.TrimSuffix(lines, "\n"), "\n") {
		if !have[l] {
			missing = append(missing, l)
		}
	}
	return missing, text, nil
}

func addLines(path, lines string) error {
	missing, text, err := missingLines(path, lines)
	if err != nil {
		return err
	}
	if len(missing) == 0 {
		return nil
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return os.WriteFile(path, []byte(text+strings.Join(missing, "\n")+"\n"), 0o644)
}

// changedFiles lists the files, from the root, that differ from HEAD,
// untracked ones included.
func (a archive) changedFiles() ([]string, error) {
	out, err := a.git("status", "--porcelain", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	var paths []string
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		paths = append(paths, f[3:])
		if f[0] == 'R' || f[0] == 'C' {
			i++ // the source of a rename
		}
	}
	return paths, nil
}

// broughtFiles lists the files a merge from before to after added or changed.
func (a archive) broughtFiles(before, after string) ([]string, error) {
	var out string
	var err error
	if before == "" {
		out, err = a.git("ls-tree", "-r", "--name-only", "-z", after)
	} else {
		out, err = a.git("diff", "--name-only", "-z", "--diff-filter=AMR", before, after)
	}
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(out, func(r rune) bool { return r == 0 }), nil
}

// noteKind is "zettel" or "summary" for a Markdown note in a scope, else "".
func noteKind(rel string) string {
	parts := strings.SplitN(rel, "/", 3)
	if len(parts) < 3 || !strings.HasSuffix(rel, ".md") {
		return ""
	}
	switch parts[1] {
	case "zettels":
		return "zettel"
	case "summaries":
		return "summary"
	}
	return ""
}

// tidyFile rewrites only the strict parts of a note: the front matter's
// strict keys, in order and in their written forms, LF endings, one final
// newline and redaction. The body, `metadata` and other keys keep their
// text. It returns what a person should look at.
func (a archive) tidyFile(rel string, keys []string) ([]string, error) {
	path := filepath.Join(a.dir, filepath.FromSlash(rel))
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var warnings []string
	text, redacted := redact(string(data))
	if redacted {
		warnings = append(warnings, "redacted text that looks like a credential")
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	kind := noteKind(rel)
	if kind == "zettel" {
		fm, body, _, ok := splitNote(text)
		if ok {
			old := fm.old
			fm = convertOld(fm, body)
			header, err := fm.render()
			if err != nil {
				return warnings, err
			}
			if old && !strings.HasPrefix(body, "\n") {
				body = "\n" + body
			}
			text = header + body
		}
	}
	text = strings.TrimRight(text, "\n") + "\n"
	if text != string(data) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return warnings, err
		}
	}
	if kind == "zettel" {
		warnings = append(warnings, checkZettel(path, keys)...)
		if t, err := parseID(strings.TrimSuffix(filepath.Base(path), ".md")); err != nil ||
			a.scope(strings.SplitN(rel, "/", 2)[0]).notePath(t) != path {
			warnings = append(warnings, "name or folder does not match a UTC timestamp")
		}
	}
	return warnings, nil
}

// projectForRepo finds the scope whose entries claim a note's `repo`, as
// resolution does: the most specific kind of entry, and only one scope.
func projectForRepo(repo string, scopes []scope, configs map[string]projectConfig) (string, bool) {
	remote, branch := parseRepo(repo)
	best := noMatch
	var names []string
	for _, s := range scopes {
		for _, entry := range configs[s.name].repos {
			kind := matchEntry(entry, remote, branch)
			if kind < best {
				best, names = kind, nil
			}
			if kind == best && kind != noMatch && !slices.Contains(names, s.name) {
				names = append(names, s.name)
			}
		}
	}
	if len(names) != 1 {
		return "", false
	}
	return names[0], true
}

// fileInbox moves inbox zettels whose `repo` a project claims into that
// project, at the same path, and returns the paths after the moves.
func (a archive) fileInbox(paths []string) ([]string, []string, error) {
	scopes, _, err := a.scopes()
	if err != nil {
		return paths, nil, err
	}
	configs := map[string]projectConfig{}
	for _, s := range scopes {
		configs[s.name], _ = s.loadProject()
	}
	var warnings []string
	out := slices.Clone(paths)
	for i, rel := range out {
		if !strings.HasPrefix(rel, inbox+"/") || noteKind(rel) != "zettel" {
			continue
		}
		from := filepath.Join(a.dir, filepath.FromSlash(rel))
		data, err := os.ReadFile(from)
		if err != nil {
			continue
		}
		fm, _, _, ok := splitNote(string(data))
		if !ok || fm.repo == "" {
			continue
		}
		name, ok := projectForRepo(fm.repo, scopes, configs)
		if !ok || name == inbox {
			continue
		}
		dest := name + strings.TrimPrefix(rel, inbox)
		to := filepath.Join(a.dir, filepath.FromSlash(dest))
		if _, err := os.Stat(to); err == nil {
			warnings = append(warnings, fmt.Sprintf("%s: not filed in %s, which has a note at %s", rel, name, dest))
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return out, warnings, err
		}
		if err := os.Rename(from, to); err != nil {
			return out, warnings, err
		}
		out[i] = dest
	}
	return out, warnings, nil
}

// tidy runs over files that changed: tidy notes and summaries, file inbox
// notes, report lint findings, then set link titles across the archive.
// Warnings go to stderr; nothing here stops a sync.
func (a archive) tidy(paths []string, now time.Time) error {
	var notes []string
	mapping := false
	for _, p := range paths {
		if noteKind(p) != "" {
			notes = append(notes, p)
		}
		mapping = mapping || path.Base(p) == sharedConfig || path.Base(p) == localConfig
	}
	if len(notes) == 0 && !mapping {
		return nil
	}
	cfg, _ := a.loadConfig()
	report := func(rel string, msgs []string) {
		for _, m := range msgs {
			fmt.Fprintf(os.Stderr, "zettel: warning: %s: %s\n", rel, m)
		}
	}
	for _, rel := range notes {
		msgs, err := a.tidyFile(rel, cfg.Keys)
		report(rel, msgs)
		if err != nil {
			return err
		}
	}
	candidates := notes
	if mapping { // a new entry can claim any inbox note
		candidates = append(slices.Clone(notes), a.inboxZettels()...)
	}
	filed, msgs, err := a.fileInbox(candidates)
	notes = filed[:len(notes)]
	report("filing", msgs)
	if err != nil {
		return err
	}
	ix, err := a.openIndex()
	if err != nil {
		return err
	}
	defer ix.Close()
	for _, rel := range notes {
		if _, err := os.Stat(filepath.Join(a.dir, filepath.FromSlash(rel))); err != nil {
			continue
		}
		findings, err := ix.lint(cfg.Lint, rel)
		if err != nil {
			return err
		}
		report(rel, findings)
	}
	_, err = ix.setLinkTitles(now)
	return err
}

// fetchIsFresh reports whether the last fetch is recent enough for a read.
func (a archive) fetchIsFresh(now time.Time) bool {
	info, err := os.Stat(filepath.Join(a.gitDir, "FETCH_HEAD"))
	return err == nil && now.Sub(info.ModTime()) < fetchFresh
}

// inboxZettels lists the inbox's notes, from the root.
func (a archive) inboxZettels() []string {
	var out []string
	filepath.WalkDir(filepath.Join(a.scope(inbox).dir, "zettels"), func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.Type().IsRegular() && strings.HasSuffix(p, ".md") {
			out = append(out, a.rel(p))
		}
		return nil
	})
	return out
}
