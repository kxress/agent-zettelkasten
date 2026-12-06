package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNoteQueries(t *testing.T) {
	a := indexArchive(t)
	day := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	mk := func(i int, body, meta string) string {
		fm := desc("note")
		fm.repo = "github.com/kxress/dotfiles@main"
		if meta != "" {
			fm.blocks = []block{{key: "metadata", text: "metadata:\n" + meta}}
		}
		p, err := a.scope(inbox).create(day.Add(time.Duration(i)*24*time.Hour), fm, body)
		if err != nil {
			t.Fatal(err)
		}
		return a.rel(p)
	}
	n0 := mk(0, "Icons #steam/icons", "  ticket: 42\n  source: {kind: chat}\n")
	n1 := mk(1, "Skin #Steam, see [["+strings.TrimSuffix(filepath.Base(n0), ".md")+"]]", "  labels: [a, b]\n")
	n2 := mk(2, "Other #steamy and [[guide]]", "")
	write(t, filepath.Join(a.dir, "desktop", "topics", "guide", "index.md"), "Guide\n")
	ix := openTestIndex(t, a)

	got := func(f noteFilter) []string {
		t.Helper()
		ns, err := ix.notes(f)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, n := range ns {
			out = append(out, n.path)
		}
		return out
	}
	check := func(name string, f noteFilter, want ...string) {
		t.Helper()
		if g := got(f); !slices.Equal(g, want) {
			t.Errorf("%s: %v, want %v", name, g, want)
		}
	}
	check("all, newest first", noteFilter{}, n2, n1, n0)
	check("tag nested and case", noteFilter{tags: []string{"steam"}}, n1, n0)
	check("tags all required", noteFilter{tags: []string{"steam/icons", "progress"}}, n0)
	check("date", noteFilter{from: day.Add(24 * time.Hour), to: day.Add(48 * time.Hour)}, n1)
	check("meta key", noteFilter{meta: []metaRule{parseMetaRule("source.kind=chat")}}, n0)
	check("meta number", noteFilter{meta: []metaRule{parseMetaRule("ticket=42")}}, n0)
	check("meta list item", noteFilter{meta: []metaRule{parseMetaRule("labels=b")}}, n1)
	check("meta missing", noteFilter{meta: []metaRule{parseMetaRule("nothing")}})
	check("backlinks", noteFilter{linksTo: n0}, n1)
	check("folder backlink", noteFilter{linksTo: "desktop/topics/guide/index.md"}, n2)
	check("repo", noteFilter{repo: func(r string) bool { return r == "github.com/kxress/dotfiles@main" }}, n2, n1, n0)
	check("other scope", noteFilter{scopes: []string{"desktop"}})

	tags, _ := ix.hashtagsInUse(nil)
	if len(tags) != 3 || tags[0] != (inUse{"steam", 1}) {
		t.Errorf("hashtags %v", tags)
	}
	keys, _ := ix.metadataKeysInUse([]string{inbox})
	if !slices.Equal(keys, []inUse{{"labels", 1}, {"source", 1}, {"ticket", 1}}) {
		t.Errorf("keys %v", keys)
	}
	id := strings.TrimSuffix(filepath.Base(n0), ".md")
	if taken, _ := ix.idTaken(id); !taken {
		t.Error("ID not taken")
	}
	hashes, _ := ix.fileHashes(filepath.ToSlash(filepath.Dir(n0)))
	if len(hashes) != 1 || len(hashes[n0]) != 12 {
		t.Errorf("hashes %v", hashes)
	}
}
