package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func indexArchive(t *testing.T) archive {
	t.Helper()
	dir := t.TempDir()
	if err := initArchive(dir, ""); err != nil {
		t.Fatal(err)
	}
	return userArchive(dir)
}

func tagged(t *testing.T, ix *index, tag string) string {
	t.Helper()
	rows, err := ix.db.Query("SELECT DISTINCT f.path FROM files f JOIN tags t ON t.file = f.id WHERE t.tag = ? ORDER BY f.path", tag)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		rows.Scan(&p)
		out = append(out, p)
	}
	return strings.Join(out, ",")
}

func openTestIndex(t *testing.T, a archive) *index {
	t.Helper()
	ix, err := a.openIndex()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ix.Close() })
	return ix
}

func TestIndexContents(t *testing.T) {
	a := indexArchive(t)
	body := "Menus vanish under #picom, see [[20261203T155100123Z|old]].\n\n## Cause\n\nOverride-redirect. ^why\n"
	fm := frontMatter{title: "picom blur hides menus", description: "Blur hides popups", tags: []string{"problem"}, repo: "github.com/kxress/x@main",
		blocks: []block{{key: "metadata", text: "metadata:\n  ticket: 42\n  source: {kind: chat}\n"}}}
	p, err := a.scope(inbox).create(time.Date(2026, 12, 3, 15, 51, 0, 0, time.UTC), fm, body)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(a.dir, "desktop", "topics", "steam.md"), "Steam notes #Steam/Icons\n")
	ix := openTestIndex(t, a)

	var kind, noteID, title, repo, branch, meta string
	var utc int64
	err = ix.db.QueryRow("SELECT kind, note_id, utc, title, repo, branch, metadata FROM files WHERE path = ?", a.rel(p)).
		Scan(&kind, &noteID, &utc, &title, &repo, &branch, &meta)
	if err != nil || kind != "zettel" || noteID != "20261203T155100000Z" || utc != time.Date(2026, 12, 3, 15, 51, 0, 0, time.UTC).UnixMilli() ||
		title != "picom blur hides menus" || repo != "github.com/kxress/x" || branch != "main" {
		t.Errorf("%v %s %s %d %s %s %s", err, kind, noteID, utc, title, repo, branch)
	}
	var ticket int
	var source string
	if err := ix.db.QueryRow("SELECT json_extract(metadata, '$.ticket'), json_extract(metadata, '$.source.kind') FROM files WHERE path = ?", a.rel(p)).Scan(&ticket, &source); err != nil || ticket != 42 || source != "chat" {
		t.Errorf("metadata %s: %d %s %v", meta, ticket, source, err)
	}
	if got := tagged(t, ix, "steam/icons"); got != "desktop/topics/steam.md" {
		t.Errorf("hashtag: %s", got)
	}
	var sources string
	ix.db.QueryRow("SELECT group_concat(tag || ':' || source, ',') FROM tags t JOIN files f ON f.id = t.file WHERE f.kind = 'zettel'").Scan(&sources)
	if sources != "problem:front matter,picom:hashtag" {
		t.Errorf("tags: %s", sources)
	}
	var target, text string
	var hasText bool
	ix.db.QueryRow("SELECT target, text, has_text FROM links").Scan(&target, &text, &hasText)
	if target != "20261203T155100123Z" || text != "old" || !hasText {
		t.Errorf("link: %s %s %v", target, text, hasText)
	}
	var heading, blk string
	ix.db.QueryRow("SELECT h.text, b.id FROM headings h JOIN blocks b ON b.file = h.file").Scan(&heading, &blk)
	if heading != "Cause" || blk != "why" {
		t.Errorf("heading %q block %q", heading, blk)
	}
	var byWord, bySuffix string
	ix.db.QueryRow("SELECT f.path FROM fts JOIN files f ON f.id = fts.rowid WHERE fts MATCH 'vanishing'").Scan(&byWord)
	ix.db.QueryRow("SELECT f.path FROM suffixes s JOIN files f ON f.id = s.file WHERE s.suffix = 'topics/steam'").Scan(&bySuffix)
	if byWord != a.rel(p) || bySuffix != "desktop/topics/steam.md" {
		t.Errorf("fts %q suffix %q", byWord, bySuffix)
	}
}

func TestIndexFreshness(t *testing.T) {
	a := indexArchive(t)
	p, _ := a.scope(inbox).create(time.Now(), desc("A"), "One #alpha")
	openTestIndex(t, a).Close()

	// A same-size edit keeping the modification time is caught by its hash.
	info, _ := os.Stat(p)
	data, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(data), "#alpha", "#gamma", 1)), 0o644)
	os.Chtimes(p, info.ModTime(), info.ModTime())
	ix := openTestIndex(t, a)
	if tagged(t, ix, "alpha") != "" || tagged(t, ix, "gamma") == "" {
		t.Error("same-second edit missed")
	}
	ix.Close()

	os.Remove(p)
	ix = openTestIndex(t, a)
	var n int
	ix.db.QueryRow("SELECT count(*) FROM files").Scan(&n)
	var fts int
	ix.db.QueryRow("SELECT count(*) FROM fts").Scan(&fts)
	if n != 0 || fts != 0 || tagged(t, ix, "gamma") != "" {
		t.Errorf("deleted file still indexed: %d files, %d fts", n, fts)
	}
}

func TestIndexRebuilds(t *testing.T) {
	a := indexArchive(t)
	a.scope(inbox).create(time.Now(), desc("A"), "#alpha")
	file := filepath.Join(a.gitDir, "zettel", "index.db")
	openTestIndex(t, a).Close()

	ix := openTestIndex(t, a)
	ix.db.Exec("PRAGMA user_version = 99")
	ix.Close()
	if ix := openTestIndex(t, a); ix.memory || tagged(t, ix, "alpha") == "" {
		t.Error("other version not rebuilt")
	} else {
		ix.Close()
	}

	ix = openTestIndex(t, a)
	ix.db.Exec("UPDATE info SET value = 'other-model' WHERE key = 'model'")
	ix.Close()
	if ix := openTestIndex(t, a); ix.memory || tagged(t, ix, "alpha") == "" {
		t.Error("other model not rebuilt")
	} else {
		var model string
		ix.db.QueryRow("SELECT value FROM info WHERE key = 'model'").Scan(&model)
		if model != modelName {
			t.Errorf("model %s", model)
		}
		ix.Close()
	}

	for _, suffix := range []string{"-wal", "-shm"} {
		os.Remove(file + suffix)
	}
	os.WriteFile(file, []byte(strings.Repeat("garbage ", 1000)), 0o644)
	if ix := openTestIndex(t, a); ix.memory || tagged(t, ix, "alpha") == "" {
		t.Error("corrupt index not rebuilt")
	}
}

func TestIndexInMemory(t *testing.T) {
	a := userArchive(t.TempDir()) // no Git directory
	a.scope(inbox).create(time.Now(), desc("A"), "#alpha")
	ix := openTestIndex(t, a)
	if !ix.memory || tagged(t, ix, "alpha") == "" {
		t.Errorf("memory %v", ix.memory)
	}
}

func TestIndexParallel(t *testing.T) {
	a := indexArchive(t)
	for i := range 20 {
		a.scope(inbox).create(time.Now().Add(time.Duration(i)*time.Second), desc("A"), "#alpha")
	}
	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ix, err := a.openIndex()
			if err != nil {
				errs <- err
				return
			}
			defer ix.Close()
			var n int
			if err := ix.db.QueryRow("SELECT count(*) FROM files").Scan(&n); err != nil || n != 20 {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("parallel: %v", err)
	}
}

func TestPathSuffixes(t *testing.T) {
	if got := strings.Join(pathSuffixes("Desktop/topics/Steam.md"), ","); got != "desktop/topics/steam,topics/steam,steam" {
		t.Error(got)
	}
}
