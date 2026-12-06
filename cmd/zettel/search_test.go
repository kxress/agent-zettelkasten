package main

import (
	"slices"
	"testing"
	"time"
)

func TestParseQuery(t *testing.T) {
	q := parseQuery([]string{`menu blur "override redirect"`, `x"y`})
	if !slices.Equal(q.words, []string{"menu", "blur", "x", "y"}) || !slices.Equal(q.phrases, []string{"override redirect"}) {
		t.Errorf("%#v", q)
	}
	if q.String() != `ranked by menu blur x y, exact "override redirect"` {
		t.Error(q.String())
	}
	if q := parseQuery([]string{"20261203T155100123Z"}); q.id == "" {
		t.Error("ID not recognized")
	}
	if m := parseQuery([]string{`a"b" OR c*`}).match(); m != `"b" AND ("a" OR "OR" OR "c*")` {
		t.Error(m)
	}
}

func searchArchive(t *testing.T) (*index, []string) {
	t.Helper()
	a := indexArchive(t)
	base := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	notes := []struct{ title, description, body string }{
		{"picom blur hides menus", "Blur hides popup menus in IceWM", "Override-redirect windows get blurred."},
		{"Steam skin colors", "The Twill palette", "Colors taken from the skin; menus are dark."},
		{"Go embedding of models", "Static embeddings built in", "Model2Vec vectors quantized to int8."},
	}
	var ids []string
	for i, n := range notes {
		fm := desc(n.description)
		fm.title = n.title
		p, err := a.scope(inbox).create(base.Add(time.Duration(i)*time.Minute), fm, n.body)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, a.rel(p))
	}
	return openTestIndex(t, a), ids
}

func hitPaths(hits []hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.path)
	}
	return out
}

func TestSearch(t *testing.T) {
	ix, rels := searchArchive(t)

	hits, err := ix.search(parseQuery([]string{"menus"}), nil)
	if err != nil || len(hits) == 0 || hits[0].path != rels[0] {
		t.Fatalf("ranked: %v %v", hitPaths(hits), err)
	}

	hits, _ = ix.search(parseQuery([]string{"menu"}), nil)
	if len(hits) < 2 || hits[0].path != rels[0] || hits[1].path != rels[1] {
		t.Errorf("stemmed, title over body: %v", hitPaths(hits))
	}

	hits, err = ix.search(parseQuery([]string{"class_g: NOT (fix"}), nil)
	if err != nil {
		t.Errorf("punctuation: %v", err)
	}

	hits, _ = ix.search(parseQuery([]string{`"override-redirect"`}), nil)
	if !slices.Equal(hitPaths(hits), rels[:1]) || hits[0].snippet == "" {
		t.Errorf("exact: %v", hitPaths(hits))
	}

	hits, _ = ix.search(parseQuery([]string{`"menus" colors`}), nil)
	for _, h := range hits {
		if h.path == rels[2] {
			t.Errorf("phrase not required: %v", hitPaths(hits))
		}
	}

	hits, _ = ix.search(parseQuery([]string{"menus"}), map[int64]bool{})
	if len(hits) != 0 {
		t.Errorf("filter ignored: %v", hitPaths(hits))
	}

	var id string
	ix.db.QueryRow("SELECT note_id FROM files WHERE path = ?", rels[1]).Scan(&id)
	hits, err = ix.search(parseQuery([]string{id}), nil)
	if err != nil || len(hits) != 3 || hits[0].path != rels[1] {
		t.Errorf("similar: %v %v", hitPaths(hits), err)
	}
	if _, err := ix.search(parseQuery([]string{"20000101T000000000Z"}), nil); err == nil {
		t.Error("unknown ID accepted")
	}
}

func TestFuse(t *testing.T) {
	a, b, c := hit{id: 1, path: "a"}, hit{id: 2, path: "b"}, hit{id: 3, path: "c"}
	got := hitPaths(fuse(2, []hit{a, b}, []hit{b, c}))
	if !slices.Equal(got, []string{"b", "a"}) {
		t.Error(got)
	}
}
