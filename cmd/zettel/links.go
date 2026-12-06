package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// target is a file a link resolves to.
type target struct {
	id         int64
	path, kind string
	title      string
}

// resolve finds the files a link target names, as Obsidian and Foam do:
// a path from the root after `/`, from the note after `./` or `../`, else
// the files whose path ends with it at a `/`, else a folder's index.md or
// README.md. Case is ignored and `.md` is optional. More than one result
// is an ambiguous link.
func (ix *index) resolve(from, name string) ([]target, error) {
	name = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(name, `\`, "/")))
	if strings.HasSuffix(name, ".md") {
		name = strings.TrimSuffix(name, ".md")
	}
	if name == "" {
		return nil, nil
	}
	exact := ""
	switch {
	case strings.HasPrefix(name, "/"):
		exact = path.Clean(name)[1:]
	case strings.HasPrefix(name, "./"), strings.HasPrefix(name, "../"):
		exact = path.Clean(path.Join(strings.ToLower(path.Dir(from)), name))
		if exact == ".." || strings.HasPrefix(exact, "../") {
			return nil, nil
		}
	}
	if exact != "" {
		found, err := ix.bySuffix(exact)
		var out []target
		for _, t := range found {
			if strings.EqualFold(markdownName(t.path), exact) {
				out = append(out, t)
			}
		}
		return out, err
	}
	found, err := ix.bySuffix(name)
	if err != nil || len(found) > 0 {
		return found, err
	}
	for _, index := range []string{"/index", "/readme"} {
		if found, err = ix.bySuffix(name + index); err != nil || len(found) > 0 {
			return found, err
		}
	}
	return nil, nil
}

// markdownName is a path without `.md`.
func markdownName(p string) string {
	if strings.EqualFold(path.Ext(p), ".md") {
		return p[:len(p)-3]
	}
	return p
}

func (ix *index) bySuffix(suffix string) ([]target, error) {
	rows, err := ix.db.Query(`SELECT f.id, f.path, f.kind, f.title FROM suffixes s JOIN files f ON f.id = s.file
		WHERE s.suffix = ? ORDER BY f.path`, suffix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.id, &t.path, &t.kind, &t.title); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// portableLink is the link target the CLI writes for a file: its bare name
// when that is unique in the archive, else its full path from the root,
// both without `.md`, which both editors resolve alike.
func (ix *index) portableLink(rel string) (string, error) {
	name := markdownName(path.Base(rel))
	found, err := ix.bySuffix(strings.ToLower(name))
	if err != nil {
		return "", err
	}
	if len(found) == 1 && found[0].path == rel {
		return name, nil
	}
	return markdownName(rel), nil
}

// linkProblems lists what the `links` lint rule reports in one file: links
// with no target or several, and headings or blocks the target lacks.
func (ix *index) linkProblems(rel string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(ix.archive.dir, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	_, body, _, _ := splitNote(string(data))
	var problems []string
	for _, l := range parseBody([]byte(body)).links {
		shown := "[[" + l.target
		if l.heading != "" {
			shown += "#" + l.heading
		}
		if l.block != "" {
			shown += "#^" + l.block
		}
		shown += "]]"
		var to target
		if l.target == "" {
			found, err := ix.bySuffix(strings.ToLower(markdownName(rel)))
			if err != nil {
				return nil, err
			}
			for _, t := range found {
				if t.path == rel {
					to = t
				}
			}
		} else {
			found, err := ix.resolve(rel, l.target)
			if err != nil {
				return nil, err
			}
			switch len(found) {
			case 0:
				problems = append(problems, fmt.Sprintf("%s links to no file", shown))
				continue
			case 1:
				to = found[0]
			default:
				var paths []string
				for _, t := range found {
					paths = append(paths, t.path)
				}
				problems = append(problems, fmt.Sprintf("%s is ambiguous: %s", shown, strings.Join(paths, ", ")))
				continue
			}
		}
		if l.heading != "" {
			for _, h := range strings.Split(l.heading, "#") {
				var n int
				if err := ix.db.QueryRow("SELECT count(*) FROM headings WHERE file = ? AND lower(text) = lower(?)", to.id, h).Scan(&n); err != nil {
					return nil, err
				}
				if n == 0 {
					problems = append(problems, fmt.Sprintf("%s: %s has no heading %q", shown, to.path, h))
				}
			}
		}
		if l.block != "" {
			var n int
			if err := ix.db.QueryRow("SELECT count(*) FROM blocks WHERE file = ? AND id = ?", to.id, l.block).Scan(&n); err != nil {
				return nil, err
			}
			if n == 0 {
				problems = append(problems, fmt.Sprintf("%s: %s has no block ^%s", shown, to.path, l.block))
			}
		}
	}
	return problems, nil
}

// cleanTitle drops what would end a link or pair with a backtick.
func cleanTitle(s string) string {
	return strings.TrimSpace(strings.NewReplacer("[", "", "]", "", "|", "", "`", "").Replace(s))
}

// linkText is the text a link to a zettel shows: its title, then each
// heading after ` > `.
func linkText(title string, l link) string {
	text := cleanTitle(title)
	if l.heading != "" {
		for _, h := range strings.Split(l.heading, "#") {
			text += " > " + cleanTitle(h)
		}
	}
	return text
}

// setLinkTitles sets the text of every wikilink to a zettel to the
// zettel's title, in every file, and returns the files it rewrote. Embeds,
// links within a note, and links to anything but one titled zettel are left
// alone. Only link text changes; the index is refreshed after.
func (ix *index) setLinkTitles(now time.Time) ([]string, error) {
	rows, err := ix.db.Query("SELECT DISTINCT f.path FROM links l JOIN files f ON f.id = l.file WHERE l.embed = 0 AND l.target != '' ORDER BY f.path")
	if err != nil {
		return nil, err
	}
	var files []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return nil, err
		}
		files = append(files, p)
	}
	rows.Close()
	var changed []string
	for _, rel := range files {
		file := filepath.Join(ix.archive.dir, filepath.FromSlash(rel))
		data, err := os.ReadFile(file)
		if err != nil {
			return changed, err
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		_, body, _, _ := splitNote(text)
		titled, err := ix.titleLinks(rel, body)
		if err != nil {
			return changed, err
		}
		if titled == body {
			continue
		}
		out := text[:len(text)-len(body)] + titled
		if err := os.WriteFile(file, []byte(out), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, rel)
	}
	if len(changed) > 0 {
		return changed, ix.refresh(now)
	}
	return changed, nil
}

// titleLinks sets the text of each link to a zettel in a body, written at
// rel, to the zettel's title.
func (ix *index) titleLinks(rel, body string) (string, error) {
	var edits []textEdit
	for _, l := range parseBody([]byte(body)).links {
		if l.embed || l.target == "" {
			continue
		}
		found, err := ix.resolve(rel, l.target)
		if err != nil {
			return body, err
		}
		if len(found) != 1 || found[0].kind != "zettel" || cleanTitle(found[0].title) == "" {
			continue
		}
		if want := linkText(found[0].title, l); !l.hasText || l.text != want {
			edits = append(edits, textEdit{l, want})
		}
	}
	if len(edits) == 0 {
		return body, nil
	}
	return string(spliceLinkTexts([]byte(body), edits)), nil
}
