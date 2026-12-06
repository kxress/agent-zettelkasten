package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"

	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/hashtag"
	"go.abhg.dev/goldmark/wikilink"
)

// markdown parses CommonMark with tables, wikilinks and Obsidian hashtags.
// Front matter is split off before parsing (see splitNote).
var markdown = goldmark.New(goldmark.WithExtensions(
	extension.Table,
	&wikilink.Extender{},
	&hashtag.Extender{Variant: hashtag.ObsidianVariant},
))

// link is a wikilink as Obsidian and Foam read it.
type link struct {
	target  string // the file part; "" links within the note
	heading string // after the first `#`, such as `Heading#Sub`
	block   string // a `#^id` block reference, without `^`
	text    string // the display text after `|`
	hasText bool
	embed   bool
	inTable bool
	// start and stop are the byte range in the body of the link's text, or
	// of its target when it has no text; link titles are spliced there.
	start, stop int
}

// document is what a note's body holds.
type document struct {
	links    []link
	tags     []string // hashtags without `#`, as written
	headings []string
	blocks   []string // block IDs without `^`
}

var blockID = regexp.MustCompile(`(?:^|\s)\^([A-Za-z0-9-]+)\s*$`)

func parseBody(body []byte) document {
	var doc document
	root := markdown.Parser().Parse(text.NewReader(body))
	ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *wikilink.Node:
			doc.links = append(doc.links, readLink(n, body))
			return ast.WalkSkipChildren, nil
		case *hashtag.Node:
			if tag, ok := readTag(n, body); ok {
				doc.tags = append(doc.tags, tag)
			}
			return ast.WalkSkipChildren, nil
		case *ast.Heading:
			doc.headings = append(doc.headings, strings.TrimSpace(string(rawLines(n, body))))
		case *ast.Paragraph, *ast.TextBlock: // a tight list item is a TextBlock
			lines := strings.Split(strings.TrimRight(string(rawLines(n, body)), "\n"), "\n")
			if m := blockID.FindStringSubmatch(lines[len(lines)-1]); m != nil {
				doc.blocks = append(doc.blocks, m[1])
			}
		}
		return ast.WalkContinue, nil
	})
	return doc
}

func rawLines(n ast.Node, src []byte) []byte {
	var b []byte
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		b = append(b, seg.Value(src)...)
	}
	return b
}

func readLink(n *wikilink.Node, src []byte) link {
	l := link{embed: n.Embed, start: -1, stop: -1}
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if t, ok := ch.(*ast.Text); ok {
			if l.start < 0 {
				l.start = t.Segment.Start
			}
			l.stop = t.Segment.Stop
		}
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		if _, ok := p.(*east.TableCell); ok {
			l.inTable = true
			break
		}
	}
	// wikilink splits at the last `#`; Obsidian and Foam split at the first.
	full := string(n.Target)
	if len(n.Fragment) > 0 {
		full += "#" + string(n.Fragment)
	}
	target, fragment, _ := strings.Cut(full, "#")
	if l.inTable {
		// `[[id\|text]]`: the `\` escapes the separator in a table cell.
		target = strings.TrimSuffix(target, `\`)
	}
	l.target = target
	if b, ok := strings.CutPrefix(fragment, "^"); ok {
		l.block = b
	} else {
		l.heading = fragment
	}
	if l.start > 0 && src[l.start-1] == '|' {
		l.hasText = true
		l.text = string(src[l.start:l.stop])
	}
	return l
}

// textEdit sets the display text of one parsed link.
type textEdit struct {
	link link
	text string
}

// spliceLinkTexts rewrites only the bytes of each link's text, so the rest
// of the body stays exactly as written. A link without text gets `|text`
// after its target, `\|text` in a table cell. Edits must come from one
// parse of body.
func spliceLinkTexts(body []byte, edits []textEdit) []byte {
	out := append([]byte(nil), body...)
	for i := len(edits) - 1; i >= 0; i-- { // links are in source order
		e := edits[i]
		l := e.link
		if l.start < 0 {
			continue
		}
		var at, end int
		var insert string
		if l.hasText {
			at, end, insert = l.start, l.stop, e.text
		} else {
			at, end = l.stop, l.stop
			insert = "|" + e.text
			if l.inTable {
				insert = `\|` + e.text
			}
		}
		out = append(out[:at], append([]byte(insert), out[end:]...)...)
	}
	return out
}

// readTag applies the rule both editors share and the extension lacks: a
// tag starts a line or follows whitespace, so `a#b` and URL fragments are
// not tags.
func readTag(n *hashtag.Node, src []byte) (string, bool) {
	t, ok := n.FirstChild().(*ast.Text)
	if !ok {
		return "", false
	}
	hash := t.Segment.Start // the segment includes the `#`
	if src[hash] != '#' {
		return "", false
	}
	if hash > 0 {
		r, _ := utf8.DecodeLastRune(src[:hash])
		if !unicode.IsSpace(r) {
			return "", false
		}
	}
	return string(n.Tag), true
}
