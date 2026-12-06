package main

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// BM25 weights of title, description and body.
const (
	titleWeight       = 10
	descriptionWeight = 4
	bodyWeight        = 1
	// rankedResults is how many results a ranked query lists; the tail of
	// a fuzzy ranking is noise.
	rankedResults = 20
	// rrfK is the usual reciprocal rank fusion constant.
	rrfK = 60
)

// query is how `find` read its words.
type query struct {
	words   []string // rank the notes
	phrases []string // must appear
	id      string   // set when the query is one note ID
}

// parseQuery joins the arguments into one query. Each "quoted phrase" must
// appear; everything else ranks. No other character is syntax.
func parseQuery(args []string) query {
	var q query
	text := strings.Join(args, " ")
	for {
		before, rest, found := strings.Cut(text, `"`)
		q.words = append(q.words, strings.FieldsFunc(before, unicode.IsSpace)...)
		if !found {
			break
		}
		phrase, after, closed := strings.Cut(rest, `"`)
		if !closed { // an unclosed quote ranks its words
			q.words = append(q.words, strings.FieldsFunc(rest, unicode.IsSpace)...)
			break
		}
		if p := strings.Join(strings.Fields(phrase), " "); p != "" {
			q.phrases = append(q.phrases, p)
		}
		text = after
	}
	if len(q.words) == 1 && len(q.phrases) == 0 && idPattern.MatchString(q.words[0]) {
		q.id = q.words[0]
	}
	return q
}

// String is the `query:` line, which shows a shell that dropped quotes.
func (q query) String() string {
	var parts []string
	if q.id != "" {
		return "note " + q.id + " and the notes most like it"
	}
	if len(q.words) > 0 {
		parts = append(parts, "ranked by "+strings.Join(q.words, " "))
	}
	for _, p := range q.phrases {
		parts = append(parts, fmt.Sprintf("exact %q", p))
	}
	if len(parts) == 0 {
		return "all notes"
	}
	return strings.Join(parts, ", ")
}

// ftsString quotes a term so no character in it is FTS5 syntax.
func ftsString(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// match is the FTS5 expression: every phrase, and any word.
func (q query) match() string {
	var parts []string
	for _, p := range q.phrases {
		parts = append(parts, ftsString(p))
	}
	var words []string
	for _, w := range q.words {
		words = append(words, ftsString(w))
	}
	if len(words) > 0 {
		parts = append(parts, "("+strings.Join(words, " OR ")+")")
	}
	return strings.Join(parts, " AND ")
}

// hit is one search result.
type hit struct {
	id                       int64
	path, title, description string
	snippet                  string
}

// search ranks zettels for a query; candidates, when not nil, limits the
// search to those file IDs, as `find`'s filters do. A query of phrases
// lists every match by BM25; a ranked one fuses BM25 with embedding
// similarity and lists the best rankedResults; a note ID lists that note,
// then the notes most like it.
func (ix *index) search(q query, candidates map[int64]bool) ([]hit, error) {
	allowed := func(id int64) bool { return candidates == nil || candidates[id] }
	if q.id != "" {
		return ix.similarTo(q.id, allowed)
	}
	if len(q.words) == 0 && len(q.phrases) == 0 {
		return nil, fmt.Errorf("the query is empty")
	}

	// BM25 over notes with any word and every phrase.
	rows, err := ix.db.Query(fmt.Sprintf(`SELECT f.id, f.path, f.title, f.description
		FROM fts JOIN files f ON f.id = fts.rowid
		WHERE fts MATCH ? AND f.kind = 'zettel'
		ORDER BY bm25(fts, %d, %d, %d), f.path`, titleWeight, descriptionWeight, bodyWeight), q.match())
	if err != nil {
		return nil, err
	}
	var lexical []hit
	for rows.Next() {
		var h hit
		if err := rows.Scan(&h.id, &h.path, &h.title, &h.description); err != nil {
			rows.Close()
			return nil, err
		}
		if allowed(h.id) {
			lexical = append(lexical, h)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(q.words) == 0 {
		return lexical, ix.snippets(q, lexical) // exact: every match
	}

	// Embedding similarity over every note, or over the phrase matches.
	vector := loadModel().embed(strings.Join(q.words, " "))
	var semantic []hit
	if vector != nil {
		phraseOK := map[int64]bool(nil)
		if len(q.phrases) > 0 {
			phraseOK = map[int64]bool{}
			for _, h := range lexical {
				phraseOK[h.id] = true
			}
		}
		semantic, err = ix.byVector(vector, func(id int64) bool {
			return allowed(id) && (phraseOK == nil || phraseOK[id])
		})
		if err != nil {
			return nil, err
		}
	}
	hits := fuse(rankedResults, lexical, semantic)
	return hits, ix.snippets(q, hits)
}

// snippets sets the snippet of each hit that matches the query's words,
// only for the hits listed, since a snippet costs more than a match.
func (ix *index) snippets(q query, hits []hit) error {
	stmt, err := ix.db.Prepare(`SELECT snippet(fts, -1, '', '', '…', 12) FROM fts WHERE fts MATCH ? AND rowid = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	match := q.match()
	for i := range hits {
		var s string
		err := stmt.QueryRow(match, hits[i].id).Scan(&s)
		if err == sql.ErrNoRows {
			continue // found by meaning alone
		}
		if err != nil {
			return err
		}
		hits[i].snippet = oneLine(s)
	}
	return nil
}

// byVector ranks zettels by cosine similarity to a unit vector.
func (ix *index) byVector(vector []float32, allowed func(int64) bool) ([]hit, error) {
	rows, err := ix.db.Query(`SELECT id, path, title, description, vector FROM files
		WHERE kind = 'zettel' AND vector IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type scored struct {
		hit
		score float32
	}
	var all []scored
	for rows.Next() {
		var s scored
		var packed []byte
		if err := rows.Scan(&s.id, &s.path, &s.title, &s.description, &packed); err != nil {
			return nil, err
		}
		if allowed(s.id) && len(packed) == vectorByteSize {
			s.score = cosine(vector, packed)
			all = append(all, s)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortStableFunc(all, func(a, b scored) int {
		if a.score != b.score {
			if a.score > b.score {
				return -1
			}
			return 1
		}
		return strings.Compare(a.path, b.path)
	})
	out := make([]hit, len(all))
	for i, s := range all {
		out[i] = s.hit
	}
	return out, nil
}

// similarTo lists a note, then the notes most like it, for duplicate checks.
func (ix *index) similarTo(id string, allowed func(int64) bool) ([]hit, error) {
	var self hit
	var packed []byte
	err := ix.db.QueryRow(`SELECT id, path, title, description, vector FROM files WHERE kind = 'zettel' AND note_id = ?`, id).
		Scan(&self.id, &self.path, &self.title, &self.description, &packed)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no note has the ID %s", id)
	}
	if err != nil {
		return nil, err
	}
	out := []hit{self}
	if len(packed) != vectorByteSize {
		return out, nil
	}
	vector := make([]float32, embedDim)
	for i, b := range packed {
		vector[i] = float32(int8(b)) / 127
	}
	similar, err := ix.byVector(vector, func(other int64) bool { return other != self.id && allowed(other) })
	if err != nil {
		return nil, err
	}
	return append(out, similar[:min(len(similar), rankedResults-1)]...), nil
}

// fuse merges rankings by reciprocal rank and keeps the best n; a note's
// snippet comes from the lexical ranking.
func fuse(n int, rankings ...[]hit) []hit {
	score := map[int64]float64{}
	first := map[int64]hit{}
	var order []int64
	for _, ranking := range rankings {
		for rank, h := range ranking {
			if _, seen := first[h.id]; !seen {
				first[h.id] = h
				order = append(order, h.id)
			}
			score[h.id] += 1 / float64(rrfK+rank+1)
		}
	}
	slices.SortStableFunc(order, func(a, b int64) int {
		switch {
		case score[a] > score[b]:
			return -1
		case score[a] < score[b]:
			return 1
		}
		return strings.Compare(first[a].path, first[b].path)
	})
	out := make([]hit, 0, min(n, len(order)))
	for _, id := range order[:min(n, len(order))] {
		out = append(out, first[id])
	}
	return out
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
