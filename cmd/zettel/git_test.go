package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// clones returns two archives that share a local bare remote.
func clones(t *testing.T) (archive, archive) {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "gitconfig")
	write(t, config, "[user]\n\tname = Test\n\temail = test@example.invalid\n")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	remote := filepath.Join(root, "remote.git")
	if _, err := runGit(root, "init", "--quiet", "--bare", "-b", "master", remote); err != nil {
		t.Fatal(err)
	}
	one, two := userArchive(filepath.Join(root, "one")), userArchive(filepath.Join(root, "two"))
	for _, a := range []archive{one, two} {
		if err := initArchive(a.dir, remote); err != nil {
			t.Fatal(err)
		}
		mustSync(t, a)
	}
	return one, two
}

func mustSync(t *testing.T, a archive) {
	t.Helper()
	if err := a.sync(); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, a archive, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(a.dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func TestConcurrentWritersConverge(t *testing.T) {
	one, two := clones(t)
	const each = 4
	var wg sync.WaitGroup
	for _, a := range []archive{one, two} {
		for range each {
			wg.Go(func() {
				if _, err := a.create(time.Now(), "Note", a.dir); err != nil {
					t.Error(err)
				}
				if err := a.sync(); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()
	mustSync(t, one)
	mustSync(t, two)
	mustSync(t, one)
	for _, a := range []archive{one, two} {
		notes, err := a.list(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
		// Two machines can pick the same millisecond; the union merge then keeps both bodies.
		if err != nil || len(notes) < each {
			t.Errorf("%s has %d notes, %v", a.dir, len(notes), err)
		}
		if status, _ := a.git("status", "--porcelain"); status != "" {
			t.Errorf("dirty: %s", status)
		}
	}
	h1, _ := one.git("rev-parse", "HEAD")
	h2, _ := two.git("rev-parse", "HEAD")
	if h1 != h2 {
		t.Errorf("clones differ: %s %s", h1, h2)
	}
}

func TestNoteConflictKeepsBothSides(t *testing.T) {
	one, two := clones(t)
	path, err := one.create(time.Now(), "Shared", "Base")
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, one)
	mustSync(t, two)
	id := strings.TrimSuffix(filepath.Base(path), ".md")
	for a, text := range map[archive]string{one: "from one", two: "from two"} {
		if _, err := a.append(id, text); err != nil {
			t.Fatal(err)
		}
	}
	mustSync(t, one)
	mustSync(t, two)
	rel, _ := filepath.Rel(one.dir, path)
	if got := read(t, two, rel); !strings.Contains(got, "from one") || !strings.Contains(got, "from two") {
		t.Errorf("merged note = %q", got)
	}
}

func TestSummaryConflictTakesUpstream(t *testing.T) {
	one, two := clones(t)
	rel := "summaries/daily/2026/12/2026-12-03.md"
	write(t, filepath.Join(one.dir, rel), "one\n")
	write(t, filepath.Join(two.dir, rel), "two\n")
	mustSync(t, one)
	mustSync(t, two)
	if got := read(t, two, rel); got != "one\n" {
		t.Errorf("summary = %q", got)
	}
	// Deleted upstream, edited locally.
	if err := os.Remove(filepath.Join(one.dir, rel)); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(two.dir, rel), "edited\n")
	mustSync(t, one)
	mustSync(t, two)
	if _, err := os.Stat(filepath.Join(two.dir, rel)); !os.IsNotExist(err) {
		t.Errorf("summary still exists: %v", err)
	}
}

func TestTopicConflictStops(t *testing.T) {
	one, two := clones(t)
	write(t, filepath.Join(one.dir, "topics/a.md"), "one\n")
	write(t, filepath.Join(two.dir, "topics/a.md"), "two\n")
	mustSync(t, one)
	err := two.sync()
	if err == nil || !strings.Contains(err.Error(), "topics/a.md") {
		t.Fatalf("err = %v", err)
	}
	if got := read(t, two, "topics/a.md"); got != "two\n" {
		t.Errorf("topic = %q", got)
	}
	if status, _ := two.git("status", "--porcelain"); status != "" {
		t.Errorf("dirty: %s", status)
	}
}

func TestOfflineKeepsCommit(t *testing.T) {
	one, two := clones(t)
	url, _ := one.git("remote", "get-url", "origin")
	one.git("remote", "set-url", "origin", filepath.Join(t.TempDir(), "missing"))
	if _, err := one.create(time.Now(), "Offline", "Body"); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err == nil {
		t.Fatal("sync without a remote succeeded")
	}
	if status, _ := one.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}
	one.git("remote", "set-url", "origin", strings.TrimSpace(url))
	mustSync(t, one)
	mustSync(t, two)
	if notes, _ := two.list(time.Now().Add(-time.Hour), time.Now().Add(time.Hour)); len(notes) != 1 {
		t.Errorf("notes = %v", notes)
	}
}
