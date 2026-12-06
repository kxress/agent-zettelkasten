package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"
	_ "modernc.org/sqlite"
)

// indexVersion is the schema's PRAGMA user_version; any other value rebuilds.
const indexVersion = 2

// recheckWindow is how close to its indexing a file's modification time
// must be for the file to be rechecked by content, as Git does.
const recheckWindow = 2 * time.Second

const indexSchema = `
CREATE TABLE info (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE files (
	id INTEGER PRIMARY KEY,
	path TEXT NOT NULL UNIQUE,    -- slash path from the archive root
	scope TEXT NOT NULL,
	kind TEXT NOT NULL,           -- zettel, summary, topic, other Markdown, or file
	note_id TEXT,                 -- a zettel's ID
	utc INTEGER,                  -- a zettel's time, Unix milliseconds
	size INTEGER NOT NULL,
	mtime INTEGER NOT NULL,       -- Unix nanoseconds
	indexed INTEGER NOT NULL,     -- Unix nanoseconds
	hash TEXT NOT NULL,           -- LF-normalized Git blob hash, 12 digits
	title TEXT NOT NULL,
	description TEXT NOT NULL,
	repo TEXT NOT NULL,
	branch TEXT NOT NULL,
	metadata TEXT,                -- JSON
	vector BLOB
);
CREATE INDEX files_note_id ON files(note_id);
CREATE TABLE tags (
	file INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
	tag TEXT NOT NULL,            -- lower case
	source TEXT NOT NULL          -- front matter or hashtag
);
CREATE INDEX tags_tag ON tags(tag);
CREATE TABLE links (
	file INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
	seq INTEGER NOT NULL,
	target TEXT NOT NULL,
	heading TEXT NOT NULL,
	block TEXT NOT NULL,
	text TEXT NOT NULL,
	has_text INTEGER NOT NULL,
	embed INTEGER NOT NULL,
	in_table INTEGER NOT NULL
);
CREATE INDEX links_target ON links(target);
CREATE TABLE headings (
	file INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
	text TEXT NOT NULL
);
CREATE TABLE blocks (
	file INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
	id TEXT NOT NULL
);
CREATE TABLE suffixes (
	file INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
	suffix TEXT NOT NULL          -- lower case, Markdown without .md
);
CREATE INDEX suffixes_suffix ON suffixes(suffix);
CREATE VIRTUAL TABLE fts USING fts5(title, description, body, tokenize = 'porter unicode61 remove_diacritics 2');
`

// index is the SQLite cache of everything queries need. It holds only data
// derived from the files and may be deleted at any time.
type index struct {
	db      *sql.DB
	archive archive
	// memory is set when the index could not be kept on disk.
	memory bool
}

var memoryWarning sync.Once

// openIndex opens `.git/zettel/index.db`, rebuilding it when it is missing,
// corrupt or from another version, or builds it in memory when it cannot
// be written, and brings it up to date.
func (a archive) openIndex() (*index, error) {
	ix, err := a.openIndexFile()
	if err != nil {
		memoryWarning.Do(func() {
			fmt.Fprintln(os.Stderr, "zettel: warning: cannot keep the index on disk, building it in memory:", err)
		})
		if ix, err = openIndexDB(a, "file::memory:", true); err != nil {
			return nil, err
		}
	}
	if err := ix.refresh(time.Now()); err != nil {
		ix.Close()
		return nil, err
	}
	return ix, nil
}

func (a archive) openIndexFile() (*index, error) {
	if _, err := os.Stat(a.gitDir); err != nil {
		return nil, errors.New("the archive has no Git directory")
	}
	dir := filepath.Join(a.gitDir, "zettel")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "index.db")
	ix, err := openIndexDB(a, file, false)
	if err == nil {
		return ix, nil
	}
	// Corrupt or unreadable: start over once.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		os.Remove(file + suffix)
	}
	return openIndexDB(a, file, false)
}

func openIndexDB(a archive, file string, memory bool) (*index, error) {
	dsn := file + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"
	if !memory {
		dsn = "file:" + filepath.ToSlash(file) + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if memory {
		db.SetMaxOpenConns(1) // each connection would have its own database
	}
	ix := &index{db: db, archive: a, memory: memory}
	if err := ix.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return ix, nil
}

// migrate creates the schema in an empty database and rejects any other
// version, so the caller rebuilds.
func (ix *index) migrate() error {
	var v int
	if err := ix.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v == indexVersion {
		var model string
		if err := ix.db.QueryRow("SELECT value FROM info WHERE key = 'model'").Scan(&model); err != nil {
			return err
		}
		if model != modelName {
			return fmt.Errorf("index built with model %s, want %s", model, modelName)
		}
		return nil
	}
	var tables int
	if err := ix.db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&tables); err != nil {
		return err
	}
	if tables > 0 {
		return fmt.Errorf("index version %d, want %d", v, indexVersion)
	}
	return ix.update(func(tx *sql.Conn) error {
		if _, err := tx.ExecContext(context.Background(), indexSchema); err != nil {
			return err
		}
		if _, err := tx.ExecContext(context.Background(), "INSERT INTO info VALUES ('model', ?)", modelName); err != nil {
			return err
		}
		_, err := tx.ExecContext(context.Background(), fmt.Sprintf("PRAGMA user_version = %d", indexVersion))
		return err
	})
}

func (ix *index) Close() error { return ix.db.Close() }

// update runs f in a `BEGIN IMMEDIATE` transaction, so readers see either
// the old index or the new one.
func (ix *index) update(f func(*sql.Conn) error) error {
	ctx := context.Background()
	conn, err := ix.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	if err := f(conn); err != nil {
		conn.ExecContext(ctx, "ROLLBACK")
		return err
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}

// indexed is what the index knows about a file before refreshing.
type indexed struct {
	id              int64
	size, mtime, at int64
	hash            string
}

// refresh parses new and changed files, rechecks by content the files
// modified within recheckWindow of their indexing, and drops deleted ones.
func (ix *index) refresh(now time.Time) error {
	scopes, _, err := ix.archive.scopes()
	if err != nil {
		return err
	}
	return ix.update(func(conn *sql.Conn) error {
		ctx := context.Background()
		known := map[string]indexed{}
		rows, err := conn.QueryContext(ctx, "SELECT id, path, size, mtime, indexed, hash FROM files")
		if err != nil {
			return err
		}
		for rows.Next() {
			var p string
			var k indexed
			if err := rows.Scan(&k.id, &p, &k.size, &k.mtime, &k.at, &k.hash); err != nil {
				rows.Close()
				return err
			}
			known[p] = k
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, s := range scopes {
			err := filepath.WalkDir(s.dir, func(p string, entry fs.DirEntry, err error) error {
				if err != nil {
					if p == s.dir && errors.Is(err, fs.ErrNotExist) {
						return nil
					}
					return err
				}
				if entry.IsDir() {
					if p != s.dir && strings.HasPrefix(entry.Name(), ".") {
						return filepath.SkipDir
					}
					return nil
				}
				if !entry.Type().IsRegular() {
					return nil
				}
				info, err := entry.Info()
				if err != nil {
					return err
				}
				rel := ix.archive.rel(p)
				seen[rel] = true
				k, ok := known[rel]
				size, mtime := info.Size(), info.ModTime().UnixNano()
				markdown := strings.EqualFold(filepath.Ext(p), ".md")
				if ok && k.size == size && k.mtime == mtime && (!markdown || k.at-mtime >= int64(recheckWindow)) {
					return nil
				}
				if !markdown {
					// Other files are indexed by name only, so links to them resolve.
					if ok {
						if err := deleteFile(ctx, conn, k.id); err != nil {
							return err
						}
					}
					return insertOther(ctx, conn, s, rel, size, mtime, now)
				}
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				hash := blobHash(data)
				if ok && k.hash == hash {
					_, err := conn.ExecContext(ctx, "UPDATE files SET size = ?, mtime = ?, indexed = ? WHERE id = ?", size, mtime, now.UnixNano(), k.id)
					return err
				}
				if ok {
					if err := deleteFile(ctx, conn, k.id); err != nil {
						return err
					}
				}
				return insertFile(ctx, conn, s, rel, data, hash, size, mtime, now)
			})
			if err != nil {
				return err
			}
		}
		for p, k := range known {
			if !seen[p] {
				if err := deleteFile(ctx, conn, k.id); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func deleteFile(ctx context.Context, conn *sql.Conn, id int64) error {
	_, err := conn.ExecContext(ctx, "DELETE FROM fts WHERE rowid = ?", id)
	if err == nil {
		_, err = conn.ExecContext(ctx, "DELETE FROM files WHERE id = ?", id)
	}
	return err
}

// fileKind is the kind a scope's top folder gives a file.
func fileKind(s scope, rel string) string {
	inScope := strings.TrimPrefix(rel, s.name+"/")
	switch strings.SplitN(inScope, "/", 2)[0] {
	case "zettels":
		return "zettel"
	case "summaries":
		return "summary"
	case "topics":
		return "topic"
	}
	return "other"
}

func insertFile(ctx context.Context, conn *sql.Conn, s scope, rel string, data []byte, hash string, size, mtime int64, now time.Time) error {
	fm, body, _, _ := splitNote(string(data))
	fm = convertOld(fm, body)
	doc := parseBody([]byte(body))
	kind := fileKind(s, rel)
	var noteID, utc any
	if kind == "zettel" {
		id := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
		if t, err := parseID(id); err == nil {
			noteID, utc = id, t.UnixMilli()
		}
	}
	repo, branch := parseRepo(fm.repo)
	res, err := conn.ExecContext(ctx, `INSERT INTO files
		(path, scope, kind, note_id, utc, size, mtime, indexed, hash, title, description, repo, branch, metadata, vector)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rel, s.name, kind, noteID, utc, size, mtime, now.UnixNano(), hash, fm.title, fm.description, repo, branch, metadataJSON(fm),
		packVector(loadModel().embed(fm.title+"\n"+fm.description+"\n"+body)))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	exec := func(query string, args ...any) {
		if err == nil {
			_, err = conn.ExecContext(ctx, query, args...)
		}
	}
	for _, t := range fm.tags {
		exec("INSERT INTO tags VALUES (?, ?, 'front matter')", id, strings.ToLower(t))
	}
	for _, t := range doc.tags {
		exec("INSERT INTO tags VALUES (?, ?, 'hashtag')", id, strings.ToLower(t))
	}
	for i, l := range doc.links {
		exec("INSERT INTO links VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", id, i, l.target, l.heading, l.block, l.text, l.hasText, l.embed, l.inTable)
	}
	for _, h := range doc.headings {
		exec("INSERT INTO headings VALUES (?, ?)", id, h)
	}
	for _, b := range doc.blocks {
		exec("INSERT INTO blocks VALUES (?, ?)", id, b)
	}
	for _, suffix := range pathSuffixes(rel) {
		exec("INSERT INTO suffixes VALUES (?, ?)", id, suffix)
	}
	exec("INSERT INTO fts (rowid, title, description, body) VALUES (?, ?, ?, ?)", id, fm.title, fm.description, body)
	return err
}

func insertOther(ctx context.Context, conn *sql.Conn, s scope, rel string, size, mtime int64, now time.Time) error {
	res, err := conn.ExecContext(ctx, `INSERT INTO files
		(path, scope, kind, size, mtime, indexed, hash, title, description, repo, branch)
		VALUES (?, ?, 'file', ?, ?, ?, '', '', '', '', '')`, rel, s.name, size, mtime, now.UnixNano())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	for _, suffix := range pathSuffixes(rel) {
		if err == nil {
			_, err = conn.ExecContext(ctx, "INSERT INTO suffixes VALUES (?, ?)", id, suffix)
		}
	}
	return err
}

// pathSuffixes lists every suffix of a path at a `/`, in lower case and,
// for Markdown, without `.md`, so a bare or partial link resolves with one lookup.
func pathSuffixes(rel string) []string {
	rel = strings.ToLower(rel)
	if strings.HasSuffix(rel, ".md") {
		rel = strings.TrimSuffix(rel, ".md")
	}
	out := []string{rel}
	for i := 0; i < len(rel); i++ {
		if rel[i] == '/' {
			out = append(out, rel[i+1:])
		}
	}
	return out
}

// metadataJSON returns the `metadata` mapping as JSON, or nil.
func metadataJSON(fm frontMatter) any {
	for _, b := range fm.blocks {
		if b.key != "metadata" {
			continue
		}
		node, err := decodeBlock(b)
		if err != nil || node.Kind != yaml.MappingNode {
			return nil
		}
		var v map[string]any
		if node.Decode(&v) != nil {
			return nil
		}
		out, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		return string(out)
	}
	return nil
}
