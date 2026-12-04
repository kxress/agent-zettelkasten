package main

import (
	"bufio"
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

// archive is a folder of notes. A user archive is a whole repository; a
// project archive is the zettelkasten folder of a project repository.
type archive struct {
	dir     string
	gitDir  string
	project bool
}

func userArchive(dir string) archive {
	return archive{dir: dir, gitDir: filepath.Join(dir, ".git")}
}

type note struct {
	id      string
	time    time.Time
	summary string
}

// openArchive returns the project archive around the current directory, or
// the user archive when there is none or user is set.
func openArchive(user bool) (archive, error) {
	if !user {
		wd, err := os.Getwd()
		if err != nil {
			return archive{}, err
		}
		if p, ok := findProject(wd); ok {
			return p, nil
		}
	}
	return openUserArchive()
}

func openUserArchive() (archive, error) {
	dir, err := archiveDir()
	if err != nil {
		return archive{}, err
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return archive{}, fmt.Errorf("no archive at %s; run `zettel init [remote]` or set ZETTEL_HOME", dir)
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

func (a archive) dayDir(t time.Time) string {
	return filepath.Join(a.dir, "zettels", filepath.FromSlash(t.UTC().Format("2006/01/02")))
}

func (a archive) notePath(t time.Time) string {
	return filepath.Join(a.dayDir(t), formatID(t)+".md")
}

// create writes a new note, moving to the next free millisecond on collision.
// The ID is also kept free in the avoid archives, which receive mirrored notes.
func (a archive) create(now time.Time, summary, body string, avoid ...archive) (string, error) {
	summary = strings.TrimSpace(summary)
	if summary == "" || strings.ContainsAny(summary, "\r\n") {
		return "", errors.New("--summary must be one non-empty line")
	}
	content := "summary: " + summary + "\n---\n\n" + strings.TrimSpace(body) + "\n"
next:
	for t := now; ; t = t.Add(time.Millisecond) {
		for _, other := range avoid {
			if _, err := os.Lstat(other.notePath(t)); err == nil {
				continue next
			}
		}
		path := a.notePath(t)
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

// append adds to a note that no daily summary lists, in this archive or in
// the others that hold a copy. The caller holds the lock.
func (a archive) append(id, body string, copies ...archive) (string, error) {
	t, err := parseID(id)
	if err != nil {
		return "", err
	}
	for _, x := range append([]archive{a}, copies...) {
		summary, err := os.ReadFile(x.summaryPath(period{daily, t.Truncate(24 * time.Hour)}))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if strings.Contains(string(summary), "[["+id+"]]") {
			return "", fmt.Errorf("%s is already in a daily summary; create a new note that links to [[%s]]", id, id)
		}
	}
	path := a.notePath(t)
	old, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	content := strings.TrimRight(string(old), "\r\n") + "\n\n" + strings.TrimSpace(body) + "\n"
	return path, os.WriteFile(path, []byte(content), 0o644)
}

// list returns notes with from <= time < to, oldest first.
func (a archive) list(from, to time.Time) ([]note, error) {
	var notes []note
	for day := from.UTC().Truncate(24 * time.Hour); day.Before(to); day = day.AddDate(0, 0, 1) {
		entries, err := os.ReadDir(a.dayDir(day))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			id, isNote := strings.CutSuffix(entry.Name(), ".md")
			t, err := parseID(id)
			if !isNote || err != nil || t.Before(from) || !t.Before(to) {
				continue
			}
			summary, err := readSummary(filepath.Join(a.dayDir(day), entry.Name()))
			if err != nil {
				summary = "(malformed: " + err.Error() + ")"
			}
			notes = append(notes, note{id, t, summary})
		}
	}
	return notes, nil
}

func readSummary(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	first, _ := r.ReadString('\n')
	second, _ := r.ReadString('\n')
	summary, ok := strings.CutPrefix(strings.TrimRight(first, "\r\n"), "summary: ")
	if !ok || strings.TrimSpace(summary) == "" {
		return "", errors.New("first line must be `summary: <text>`")
	}
	if strings.TrimRight(second, "\r\n") != "---" {
		return "", errors.New("second line must be `---`")
	}
	return summary, nil
}

// check returns one message per malformed note.
func (a archive) check() ([]string, error) {
	var problems []string
	root := filepath.Join(a.dir, "zettels")
	problems = append(problems, a.checkSummaries()...)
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
		rel, _ := filepath.Rel(a.dir, path)
		rel = filepath.ToSlash(rel)
		t, err := parseID(strings.TrimSuffix(entry.Name(), ".md"))
		if err != nil || a.notePath(t) != path {
			problems = append(problems, rel+": name or folder does not match a UTC timestamp")
			return nil
		}
		if _, err := readSummary(path); err != nil {
			problems = append(problems, rel+": "+err.Error())
		}
		return nil
	})
	return problems, err
}

// count returns the number of files that are named and placed like notes.
func (a archive) count() int {
	n := 0
	filepath.WalkDir(filepath.Join(a.dir, "zettels"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if t, err := parseID(strings.TrimSuffix(entry.Name(), ".md")); err == nil && a.notePath(t) == path {
				n++
			}
		}
		return nil
	})
	return n
}

// localRange turns inclusive local dates into a half-open time range.
// Both default to today; a lone --from runs to today, a lone --to is one day.
func localRange(from, to string, now time.Time) (time.Time, time.Time, error) {
	today := now.Format(time.DateOnly)
	if to == "" {
		to = today
		if from == "" {
			from = today
		}
	}
	if from == "" {
		from = to
	}
	start, err := time.ParseInLocation(time.DateOnly, from, now.Location())
	if err != nil {
		return start, start, fmt.Errorf("--from must be YYYY-MM-DD, got %q", from)
	}
	end, err := time.ParseInLocation(time.DateOnly, to, now.Location())
	if err != nil {
		return start, end, fmt.Errorf("--to must be YYYY-MM-DD, got %q", to)
	}
	if end.Before(start) {
		return start, end, errors.New("--to is before --from")
	}
	return start, end.AddDate(0, 0, 1), nil
}
