package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// project returns a project archive in a fresh repository with one commit,
// and a user archive with a remote, selected through ZETTEL_HOME.
func project(t *testing.T) (p, user, other archive) {
	t.Helper()
	user, other = clones(t)
	t.Setenv("ZETTEL_HOME", user.dir)
	repo := t.TempDir()
	if _, err := runGit(repo, "init", "--quiet", "-b", "master"); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "README.md"), "project\n")
	if _, err := runGit(repo, "add", "README.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := runGit(repo, "commit", "--quiet", "-m", "Start"); err != nil {
		t.Fatal(err)
	}
	p, err := initProject(repo)
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, p)
	return p, user, other
}

func repoOf(p archive) string { return filepath.Dir(p.dir) }

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runGit(dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

func TestFindProject(t *testing.T) {
	p, user, _ := project(t)
	sub := filepath.Join(repoOf(p), "src", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	found, ok := findProject(sub)
	if !ok || !sameDir(found.dir, p.dir) || !found.project {
		t.Fatalf("found %+v, %v", found, ok)
	}
	if _, ok := findProject(user.dir); ok {
		t.Error("the user archive was taken for a project")
	}

	// A zettelkasten folder without the marker, such as a v1 journal, is not an archive.
	v1 := t.TempDir()
	git(t, v1, "init", "--quiet", "-b", "master")
	write(t, filepath.Join(v1, "zettelkasten", "zettels", "old.md"), "old\n")
	if _, ok := findProject(v1); ok {
		t.Error("a folder without the marker was taken for a project")
	}
	if _, err := initProject(v1); err == nil || !strings.Contains(err.Error(), "zettel-migrate") {
		t.Errorf("init over a v1 folder: %v", err)
	}
}

func TestProjectCommitLeavesOtherWorkStaged(t *testing.T) {
	p, _, _ := project(t)
	repo := repoOf(p)
	write(t, filepath.Join(repo, "README.md"), "changed\n")
	git(t, repo, "add", "README.md")
	if _, err := p.create(time.Now(), "Note", "Body"); err != nil {
		t.Fatal(err)
	}
	mustSync(t, p)
	files := git(t, repo, "show", "--name-only", "--format=", "HEAD")
	if !strings.HasPrefix(files, "zettelkasten/zettels/") || strings.Contains(files, "README") {
		t.Errorf("last commit has %q", files)
	}
	if staged := git(t, repo, "diff", "--cached", "--name-only"); staged != "README.md" {
		t.Errorf("staged = %q", staged)
	}
	if git(t, repo, "remote") != "" {
		t.Error("the project gained a remote")
	}
}

func TestProjectHookFailureKeepsNote(t *testing.T) {
	p, _, _ := project(t)
	write(t, filepath.Join(p.gitDir, "hooks", "pre-commit"), "#!/bin/sh\necho no >&2\nexit 1\n")
	os.Chmod(filepath.Join(p.gitDir, "hooks", "pre-commit"), 0o755)
	path, err := p.create(time.Now(), "Note", "Body")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.commitProject(); err == nil {
		t.Fatal("the hook did not run")
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}

func TestProjectSkipsCommitDuringMerge(t *testing.T) {
	p, _, _ := project(t)
	write(t, filepath.Join(p.gitDir, "MERGE_HEAD"), "0000000000000000000000000000000000000000\n")
	if _, err := p.create(time.Now(), "Note", "Body"); err != nil {
		t.Fatal(err)
	}
	before := git(t, repoOf(p), "rev-parse", "HEAD")
	if err := p.commitProject(); err == nil {
		t.Error("committed during a merge")
	}
	if git(t, repoOf(p), "rev-parse", "HEAD") != before {
		t.Error("HEAD moved")
	}
}

func TestPropagation(t *testing.T) {
	p, user, other := project(t)
	path, err := p.create(time.Now(), "Mine", "Body")
	if err != nil {
		t.Fatal(err)
	}
	// A teammate's note arrives with a pull, outside the CLI.
	teammate := userArchive(p.dir).notePath(time.Date(2026, 1, 2, 3, 4, 5, 6e6, time.UTC))
	write(t, teammate, "summary: Theirs\n---\n\nBody\n")
	mustSync(t, p)

	mustSync(t, other)
	for _, src := range []string{path, teammate} {
		rel, _ := filepath.Rel(p.dir, src)
		want, _ := os.ReadFile(src)
		if got := read(t, other, rel); got != string(want) {
			t.Errorf("%s: got %q", rel, got)
		}
	}

	// Deleting in the project does not delete the user copy.
	if err := os.Remove(teammate); err != nil {
		t.Fatal(err)
	}
	mustSync(t, p)
	rel, _ := filepath.Rel(p.dir, teammate)
	if _, err := os.Stat(filepath.Join(user.dir, rel)); err != nil {
		t.Error("the deletion propagated:", err)
	}
	if n, err := p.mirror(user); err != nil || n != 0 {
		t.Errorf("second mirror copied %d, %v", n, err)
	}
}

func TestProjectWithoutUserArchive(t *testing.T) {
	p, _, _ := project(t)
	t.Setenv("ZETTEL_HOME", filepath.Join(t.TempDir(), "missing"))
	if _, err := p.create(time.Now(), "Note", "Body"); err != nil {
		t.Fatal(err)
	}
	mustSync(t, p)
}

func TestCreateAvoidsUserIDs(t *testing.T) {
	p, user := userArchive(t.TempDir()), userArchive(t.TempDir())
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	write(t, user.notePath(now), "summary: Taken\n---\n\nBody\n")
	path, err := p.create(now, "New", "Body", user)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "20261203T100000001Z.md" {
		t.Errorf("path = %s", path)
	}
}

func TestParseTime(t *testing.T) {
	now := time.Now()
	for in, want := range map[string]string{
		"":                          formatID(now),
		"2026-10-30T03:39:56Z":      "20261030T033956000Z",
		"2026-10-30T05:39:56+02:00": "20261030T033956000Z",
		"20261030T033956123Z":       "20261030T033956123Z",
	} {
		got, err := parseTime(in, now)
		if err != nil || formatID(got) != want {
			t.Errorf("%q: %s, %v", in, formatID(got), err)
		}
	}
	if _, err := parseTime("yesterday", now); err == nil {
		t.Error("accepted yesterday")
	}
}
