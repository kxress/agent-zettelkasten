package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// idLayout needs the dot for fractional seconds; IDs are stored without it.
const idLayout = "20060102T150405.000Z"

var idPattern = regexp.MustCompile(`^\d{8}T\d{9}Z$`)

// archive is the notes repository.
type archive struct {
	dir    string
	gitDir string
}

func userArchive(dir string) archive {
	return archive{dir: dir, gitDir: filepath.Join(dir, ".git")}
}

// openUserArchive returns the archive, creating it on first use.
func openUserArchive() (archive, error) {
	dir, err := archiveDir()
	if err != nil {
		return archive{}, err
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		if err := initArchive(dir, ""); err != nil {
			return archive{}, err
		}
		fmt.Fprintln(stderr, "zettel: created an archive at "+dir+"; add a remote with `git remote add origin <url>` to sync it")
	}
	return userArchive(dir), nil
}

func archiveDir() (string, error) {
	if dir := os.Getenv("ZETTEL_HOME"); dir != "" {
		return filepath.Abs(dir)
	}
	docs, err := documentsDir()
	if err != nil {
		return "", fmt.Errorf("cannot find the Documents folder; set ZETTEL_HOME: %w", err)
	}
	return filepath.Join(docs, "zettelkasten"), nil
}

func formatID(t time.Time) string {
	return strings.Replace(t.UTC().Format(idLayout), ".", "", 1)
}

func parseID(id string) (time.Time, error) {
	if !idPattern.MatchString(id) {
		return time.Time{}, fmt.Errorf("invalid note ID %q", id)
	}
	t, err := time.Parse(idLayout, id[:15]+"."+id[15:])
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid note ID %q", id)
	}
	return t, nil
}

func (s scope) dayDir(t time.Time) string {
	return filepath.Join(s.dir, "zettels", filepath.FromSlash(t.UTC().Format("2006/01/02")))
}

func (s scope) notePath(t time.Time) string {
	return filepath.Join(s.dayDir(t), formatID(t)+".md")
}

// create writes a new note, moving to the next free millisecond on collision.
func (s scope) create(now time.Time, fm frontMatter, body string) (string, error) {
	fm.title = strings.TrimSpace(fm.title)
	fm.description = strings.TrimSpace(fm.description)
	for flag, value := range map[string]string{"--title": fm.title, "--description": fm.description} {
		if value == "" || strings.ContainsAny(value, "\r\n") {
			return "", fmt.Errorf("%s must be one non-empty line", flag)
		}
	}
	header, err := fm.render()
	if err != nil {
		return "", err
	}
	content := header + "\n" + strings.TrimSpace(body) + "\n"
	for t := now; ; t = t.Add(time.Millisecond) {
		if s.archive.idTakenElsewhere(t, s.name) {
			continue
		}
		path := s.notePath(t)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(content)
		if err = errors.Join(err, f.Close()); err != nil {
			os.Remove(path)
			return "", err
		}
		return path, nil
	}
}

// readSummary returns a note's description, from front matter or from the
// v0.3 `summary:` header.
func readSummary(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	fm, _, _, ok := splitNote(string(data))
	if !ok {
		return "", errors.New("no front matter")
	}
	if fm.title == "" {
		return "", errors.New("no `title`")
	}
	if fm.description == "" {
		return "", errors.New("no `description`")
	}
	return fm.description, nil
}

// checkZettel lists what is wrong with one zettel's front matter.
func checkZettel(path string, keys []string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	fm, body, issues, ok := splitNote(string(data))
	if !ok {
		return []string{"no front matter"}
	}
	fm = convertOld(fm, body)
	var out []string
	missing, _ := fm.textIssues(true)
	issues = append(issues, missing...)
	issues = append(issues, zettelTagIssues(fm)...)
	issues = append(issues, fm.metadataIssues()...)
	issues = append(issues, fm.unknownKeys(keys)...)
	for _, i := range issues {
		out = append(out, i.message)
	}
	return out
}

// check returns one message per malformed note in the scope.
func (s scope) check(keys []string) ([]string, error) {
	var problems []string
	root := filepath.Join(s.dir, "zettels")
	problems = append(problems, s.checkSummaries()...)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel := s.archive.rel(path)
		t, err := parseID(strings.TrimSuffix(entry.Name(), ".md"))
		if err != nil || s.notePath(t) != path {
			problems = append(problems, rel+": name or folder does not match a UTC timestamp")
			return nil
		}
		for _, msg := range checkZettel(path, keys) {
			problems = append(problems, rel+": "+msg)
		}
		return nil
	})
	if s.name == inbox {
		topics, _ := filepath.Glob(filepath.Join(s.dir, "topics", "*.md"))
		for _, t := range topics {
			problems = append(problems, s.archive.rel(t)+": "+inboxTopicAdvice)
		}
	}
	return problems, err
}

// count returns the number of files that are named and placed like notes.
func (s scope) count() int {
	n := 0
	filepath.WalkDir(filepath.Join(s.dir, "zettels"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if t, err := parseID(strings.TrimSuffix(entry.Name(), ".md")); err == nil && s.notePath(t) == path {
				n++
			}
		}
		return nil
	})
	return n
}

// check reports problems in the layout and in every scope.
func (a archive) check() ([]string, int, error) {
	scopes, problems, err := a.scopes()
	if err != nil {
		return nil, 0, err
	}
	cfg, cfgProblems := a.loadConfig()
	problems = append(problems, cfgProblems...)
	notes := 0
	for _, s := range scopes {
		p, err := s.check(cfg.Keys)
		if err != nil {
			return nil, 0, err
		}
		problems = append(problems, p...)
		_, p = s.loadProject()
		problems = append(problems, p...)
		notes += s.count()
	}
	problems = append(problems, a.settingsProblems()...)
	ix, err := a.openIndex()
	if err != nil {
		return nil, 0, err
	}
	defer ix.Close()
	files, err := ix.strings("SELECT path FROM files WHERE kind != 'file' ORDER BY path")
	if err != nil {
		return nil, 0, err
	}
	for _, rel := range files {
		findings, err := ix.lint(cfg.Lint, rel)
		if err != nil {
			return nil, 0, err
		}
		for _, f := range findings {
			problems = append(problems, rel+": "+f)
		}
	}
	return problems, notes, nil
}

func (a archive) rel(path string) string {
	rel, err := filepath.Rel(a.dir, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// idTakenElsewhere reports whether another scope has a note with t's ID, as
// IDs are unique across the archive.
func (a archive) idTakenElsewhere(t time.Time, except string) bool {
	entries, _ := os.ReadDir(a.dir)
	for _, e := range entries {
		if e.IsDir() && e.Name() != except && e.Name()[0] != '.' {
			if _, err := os.Stat(a.scope(e.Name()).notePath(t)); err == nil {
				return true
			}
		}
	}
	return false
}
