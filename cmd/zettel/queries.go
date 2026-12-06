package main

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
)

// noteFilter narrows `find`. Zero fields match everything.
type noteFilter struct {
	scopes   []string  // nil: every scope
	from, to time.Time // inclusive start, exclusive end
	tags     []string  // all required, nested ones included
	meta     []metaRule
	linksTo  string            // a path from the root, resolved already
	repo     func(string) bool // matches a note's `repo`
}

// metaRule is `--meta <key>[=<value>]`, nested at `.`.
type metaRule struct {
	key, value string
	hasValue   bool
}

func parseMetaRule(s string) metaRule {
	key, value, ok := strings.Cut(s, "=")
	return metaRule{strings.TrimSpace(key), strings.TrimSpace(value), ok}
}

// note is a zettel as the index holds it.
type note struct {
	id                       int64
	path, scope, noteID      string
	utc                      time.Time
	title, description, repo string
}

// notes lists the zettels a filter matches, newest first.
func (ix *index) notes(f noteFilter) ([]note, error) {
	where := []string{"f.kind = 'zettel'"}
	var args []any
	if f.scopes != nil {
		if len(f.scopes) == 0 {
			return nil, nil
		}
		where = append(where, "f.scope IN ("+strings.TrimSuffix(strings.Repeat("?,", len(f.scopes)), ",")+")")
		for _, s := range f.scopes {
			args = append(args, s)
		}
	}
	if !f.from.IsZero() {
		where = append(where, "f.utc >= ?")
		args = append(args, f.from.UnixMilli())
	}
	if !f.to.IsZero() {
		where = append(where, "f.utc < ?")
		args = append(args, f.to.UnixMilli())
	}
	for _, tag := range f.tags {
		tag = strings.ToLower(strings.TrimPrefix(tag, "#"))
		where = append(where, "EXISTS (SELECT 1 FROM tags t WHERE t.file = f.id AND (t.tag = ? OR substr(t.tag, 1, ?) = ?))")
		args = append(args, tag, len(tag)+1, tag+"/")
	}
	rows, err := ix.db.Query(`SELECT f.id, f.path, f.scope, f.note_id, f.utc, f.title, f.description, f.repo, f.branch, f.metadata
		FROM files f WHERE `+strings.Join(where, " AND ")+` ORDER BY f.utc DESC, f.path`, args...)
	if err != nil {
		return nil, err
	}
	var out []note
	for rows.Next() {
		var n note
		var utc int64
		var branch string
		var meta *string
		if err := rows.Scan(&n.id, &n.path, &n.scope, &n.noteID, &utc, &n.title, &n.description, &n.repo, &branch, &meta); err != nil {
			rows.Close()
			return nil, err
		}
		n.utc = time.UnixMilli(utc).UTC()
		if branch != "" {
			n.repo += "@" + branch
		}
		if f.repo != nil && !f.repo(n.repo) {
			continue
		}
		if !metaMatches(meta, f.meta) {
			continue
		}
		out = append(out, n)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if f.linksTo != "" {
		from, err := ix.backlinks(f.linksTo)
		if err != nil {
			return nil, err
		}
		out = slices.DeleteFunc(out, func(n note) bool { return !from[n.id] })
	}
	return out, nil
}

// metaMatches applies every rule to a note's `metadata` JSON.
func metaMatches(meta *string, rules []metaRule) bool {
	if len(rules) == 0 {
		return true
	}
	if meta == nil {
		return false
	}
	var v any
	if json.Unmarshal([]byte(*meta), &v) != nil {
		return false
	}
	for _, r := range rules {
		value, ok := v, true
		for _, part := range strings.Split(r.key, ".") {
			m, isMap := value.(map[string]any)
			if !isMap {
				ok = false
				break
			}
			if value, ok = m[part]; !ok {
				break
			}
		}
		if !ok {
			return false
		}
		if r.hasValue && !metaValueIs(value, r.value) {
			return false
		}
	}
	return true
}

// metaValueIs compares a scalar, or any item of a list, as text.
func metaValueIs(v any, want string) bool {
	if list, ok := v.([]any); ok {
		return slices.ContainsFunc(list, func(item any) bool { return metaValueIs(item, want) })
	}
	switch x := v.(type) {
	case nil:
		return want == "" || want == "null"
	case string:
		return x == want
	case map[string]any:
		return false
	default:
		return fmt.Sprint(x) == want
	}
}

// backlinks lists the files with a link that resolves to rel.
func (ix *index) backlinks(rel string) (map[int64]bool, error) {
	// A link can name rel only by a suffix of it, or by its folder when rel
	// is the folder's index or README; compare last parts before resolving.
	base := strings.ToLower(path.Base(markdownName(rel)))
	names := map[string]bool{base: true}
	if base == "index" || base == "readme" {
		names[strings.ToLower(path.Base(path.Dir(rel)))] = true
	}
	rows, err := ix.db.Query(`SELECT DISTINCT f.id, f.path, l.target FROM links l JOIN files f ON f.id = l.file`)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		id         int64
		from, name string
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.from, &c.name); err != nil {
			rows.Close()
			return nil, err
		}
		last := strings.ToLower(strings.TrimRight(strings.ReplaceAll(c.name, `\`, "/"), "/ "))
		last = strings.TrimSpace(path.Base(markdownName(last)))
		if names[last] {
			candidates = append(candidates, c)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := map[int64]bool{}
	for _, c := range candidates {
		if out[c.id] {
			continue
		}
		found, err := ix.resolve(c.from, c.name)
		if err != nil {
			return nil, err
		}
		if len(found) == 1 && found[0].path == rel {
			out[c.id] = true
		}
	}
	return out, nil
}

// inUse counts, for `where`, what notes in the scopes use: hashtags, and
// top-level `metadata` keys.
type inUse struct {
	name  string
	count int
}

func (ix *index) hashtagsInUse(scopes []string) ([]inUse, error) {
	return ix.counts(`SELECT t.tag, count(DISTINCT t.file) FROM tags t JOIN files f ON f.id = t.file
		WHERE t.source = 'hashtag' AND `+scopeClause(scopes)+` GROUP BY t.tag ORDER BY t.tag`, scopeArgs(scopes)...)
}

func (ix *index) metadataKeysInUse(scopes []string) ([]inUse, error) {
	return ix.counts(`SELECT j.key, count(DISTINCT f.id) FROM files f, json_each(f.metadata) j
		WHERE json_type(f.metadata) = 'object' AND `+scopeClause(scopes)+` GROUP BY j.key ORDER BY j.key`, scopeArgs(scopes)...)
}

func scopeClause(scopes []string) string {
	if scopes == nil {
		return "1"
	}
	return "f.scope IN (SELECT value FROM json_each(?))"
}

func scopeArgs(scopes []string) []any {
	if scopes == nil {
		return nil
	}
	data, _ := json.Marshal(append([]string{}, scopes...))
	return []any{string(data)}
}

func (ix *index) counts(query string, args ...any) ([]inUse, error) {
	rows, err := ix.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []inUse
	for rows.Next() {
		var u inUse
		if err := rows.Scan(&u.name, &u.count); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// idTaken reports whether a zettel in any scope has the ID.
func (ix *index) idTaken(id string) (bool, error) {
	var n int
	err := ix.db.QueryRow(`SELECT count(*) FROM files WHERE kind = 'zettel' AND note_id = ?`, id).Scan(&n)
	return n > 0, err
}

// fileHashes maps the paths under a folder, from the root, to their hashes,
// as summaries compare their children.
func (ix *index) fileHashes(dir string) (map[string]string, error) {
	rows, err := ix.db.Query(`SELECT path, hash FROM files WHERE substr(path, 1, ?) = ?`, len(dir)+1, dir+"/")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var p, h string
		if err := rows.Scan(&p, &h); err != nil {
			return nil, err
		}
		out[p] = h
	}
	return out, rows.Err()
}
