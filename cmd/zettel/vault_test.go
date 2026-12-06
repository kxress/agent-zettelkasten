package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// copyVault copies testdata/vault into a new archive.
func copyVault(t *testing.T) archive {
	t.Helper()
	a := indexArchive(t)
	err := os.CopyFS(a.dir, os.DirFS(filepath.Join("testdata", "vault")))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// TestVault checks the fixture vault that release task 11.2 opens in
// Obsidian: check reports only the ambiguous link and the hashtag outside
// the rule, and link titles are already set.
func TestVault(t *testing.T) {
	a := copyVault(t)
	problems, notes, err := a.check()
	want := []string{
		"desktop/zettels/2026/12/04/20261204T090000000Z.md: hashtag #y1984 is not in the zettel.toml `tags` rule",
		"desktop/zettels/2026/12/04/20261204T090000000Z.md: [[notes]] is ambiguous: desktop/topics/notes.md, laptop/topics/notes.md",
	}
	if err != nil || notes != 2 || strings.Join(problems, "\n") != strings.Join(want, "\n") {
		t.Errorf("%d notes, %v:\n%s", notes, err, strings.Join(problems, "\n"))
	}
	ix := openTestIndex(t, a)
	if changed, err := ix.setLinkTitles(time.Now()); err != nil || len(changed) > 0 {
		t.Errorf("link titles changed %v, %v", changed, err)
	}
	tags, _ := ix.strings(`SELECT t.tag || ':' || t.source FROM tags t JOIN files f ON f.id = t.file
		WHERE f.path LIKE 'desktop/zettels/%' ORDER BY t.tag, t.source`)
	if got := strings.Join(tags, ","); got != "reference:front matter,steam/icons:hashtag,y1984:hashtag" {
		t.Errorf("tags: %s", got)
	}
	links, _ := ix.strings(`SELECT count(*) FROM links l JOIN files f ON f.id = l.file WHERE f.path LIKE 'desktop/zettels/%'`)
	if links[0] != "12" {
		t.Errorf("links: %s", links[0])
	}
}
