package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// benchNotes is the archive size the design targets.
const benchNotes = 10000

var benchWords = strings.Fields(`picom blur menu popup window compositor steam skin icon theme
color palette panel conky sidebar font render shadow opacity rule config build release
deploy runner docker forgejo action secret token branch merge conflict commit push sync
index query search embedding vector model token parser link tag summary daily monthly
note archive project folder repository remote worktree rotation display touch screen`)

// benchArchive writes n notes with random words, tags and links, once per
// run, and returns the archive.
func benchArchive(b *testing.B, n int) archive {
	b.Helper()
	dir := b.TempDir()
	if err := initArchive(dir, ""); err != nil {
		b.Fatal(err)
	}
	a := userArchive(dir)
	r := rand.New(rand.NewPCG(1, 2))
	words := func(k int) string {
		out := make([]string, k)
		for i := range out {
			out[i] = benchWords[r.IntN(len(benchWords))]
		}
		return strings.Join(out, " ")
	}
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var ids []string
	for i := range n {
		t := start.Add(time.Duration(i) * 97 * time.Minute)
		fm := frontMatter{title: words(6), description: words(15), tags: []string{tagNames[r.IntN(len(tagNames))]}}
		body := words(150) + " #" + benchWords[r.IntN(len(benchWords))]
		if len(ids) > 0 {
			body += fmt.Sprintf("\n\nSee [[%s]].\n", ids[r.IntN(len(ids))])
		}
		p := a.scope(inbox).notePath(t)
		os.MkdirAll(filepath.Dir(p), 0o755)
		header, err := fm.render()
		if err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(header+"\n"+body+"\n"), 0o644); err != nil {
			b.Fatal(err)
		}
		ids = append(ids, formatID(t))
	}
	return a
}

// BenchmarkModelLoad is paid once per process that embeds.
func BenchmarkModelLoad(b *testing.B) {
	for b.Loop() {
		parseModel()
	}
}

func BenchmarkIndex(b *testing.B) {
	a := benchArchive(b, benchNotes)
	file := filepath.Join(a.gitDir, "zettel", "index.db")

	b.Run("cold build", func(b *testing.B) {
		for b.Loop() {
			for _, s := range []string{"", "-wal", "-shm"} {
				os.Remove(file + s)
			}
			ix, err := a.openIndex()
			if err != nil {
				b.Fatal(err)
			}
			ix.Close()
		}
	})
	ix, err := a.openIndex()
	if err != nil {
		b.Fatal(err)
	}
	ix.Close()
	open := func(b *testing.B) *index {
		ix, err := a.openIndex() // includes the freshness walk
		if err != nil {
			b.Fatal(err)
		}
		return ix
	}
	b.Run("warm open", func(b *testing.B) {
		for b.Loop() {
			open(b).Close()
		}
	})
	b.Run("warm find", func(b *testing.B) {
		for b.Loop() {
			ix := open(b)
			if ns, err := ix.notes(noteFilter{tags: []string{"progress"}}); err != nil || len(ns) == 0 {
				b.Fatal(err)
			}
			ix.Close()
		}
	})
	b.Run("warm find query", func(b *testing.B) {
		for b.Loop() {
			ix := open(b)
			if hits, err := ix.search(parseQuery([]string{"menus vanish under the compositor"}), nil); err != nil || len(hits) == 0 {
				b.Fatal(err)
			}
			ix.Close()
		}
	})
	b.Run("warm where", func(b *testing.B) {
		for b.Loop() {
			ix := open(b)
			ix.hashtagsInUse(nil)
			ix.metadataKeysInUse(nil)
			ix.Close()
		}
	})
	b.Run("check", func(b *testing.B) {
		for b.Loop() {
			if _, _, err := a.check(); err != nil {
				b.Fatal(err)
			}
		}
	})
}
