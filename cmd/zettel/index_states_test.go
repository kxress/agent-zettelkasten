package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// snapshot runs every kind of query and prints the answers.
func snapshot(t *testing.T, a archive) string {
	t.Helper()
	ix, err := a.openIndex()
	if err != nil {
		t.Fatal(err)
	}
	defer ix.Close()
	var b strings.Builder
	all, err := ix.notes(noteFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range all {
		fmt.Fprintln(&b, "note", n.path, n.title, n.description)
	}
	tagged, _ := ix.notes(noteFilter{tags: []string{"steam"}})
	fmt.Fprintln(&b, "tag", len(tagged))
	back, _ := ix.notes(noteFilter{linksTo: all[len(all)-1].path})
	fmt.Fprintln(&b, "backlinks", len(back))
	for _, q := range []string{"menus picom", `"class_g"`, "class_g: NOT (fix"} {
		hits, err := ix.search(parseQuery([]string{q}), nil)
		fmt.Fprintln(&b, "search", q, hitPaths(hits), err)
	}
	tags, _ := ix.hashtagsInUse(nil)
	fmt.Fprintln(&b, "hashtags", tags)
	return b.String()
}

func TestQueriesSurviveIndexStates(t *testing.T) {
	a := indexArchive(t)
	day := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	first, _ := a.scope(inbox).create(day, desc("picom blur hides menus"), "Fix with `class_g` rules. #steam")
	id := strings.TrimSuffix(filepath.Base(first), ".md")
	a.scope(inbox).create(day.Add(time.Hour), desc("Steam skin"), "See [["+id+"]]. #steam/icons")
	want := snapshot(t, a)
	if !strings.Contains(want, "backlinks 1") || !strings.Contains(want, "tag 2") {
		t.Fatalf("baseline:\n%s", want)
	}
	dir := filepath.Join(a.gitDir, "zettel")
	file := filepath.Join(dir, "index.db")
	removeIndex := func() {
		for _, s := range []string{"", "-wal", "-shm"} {
			os.Remove(file + s)
		}
	}

	states := []struct {
		name  string
		setup func()
		undo  func()
	}{
		{"deleted", func() { os.RemoveAll(dir) }, nil},
		{"corrupt", func() { removeIndex(); os.WriteFile(file, []byte(strings.Repeat("junk", 500)), 0o644) }, nil},
		{"older schema", func() {
			ix, _ := a.openIndex()
			ix.db.Exec("PRAGMA user_version = 1")
			ix.Close()
		}, nil},
		{"unwritable", func() { os.RemoveAll(dir); os.WriteFile(dir, nil, 0o644) }, func() { os.Remove(dir) }},
	}
	for _, s := range states {
		s.setup()
		if got := snapshot(t, a); got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", s.name, got, want)
		}
		if s.undo != nil {
			s.undo()
		}
	}

	// A note merged in by hand, outside the CLI, is found at once.
	other := a.scope(inbox).notePath(day.Add(2 * time.Hour))
	os.MkdirAll(filepath.Dir(other), 0o755)
	write(t, other, "---\ntitle: merged\ndescription: from elsewhere\ntags: [idea]\n---\nAlso [["+id+"]] #steam\n")
	if got := snapshot(t, a); !strings.Contains(got, "backlinks 2") || !strings.Contains(got, "tag 3") {
		t.Errorf("hand-merged note:\n%s", got)
	}
}
