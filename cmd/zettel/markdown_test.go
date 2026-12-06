package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseLinks(t *testing.T) {
	body := "See [[20261203T155100123Z]] and [[id#Cause|old text]], [[x#Heading#Sub]],\n" +
		"[[x#^b1|t]], ![[pic.png]], [[#Local]] and [[desktop/summaries/daily/2026/12/2026-12-03]].\n\n" +
		"| a | b |\n|---|---|\n| [[tid\\|Title here]] | x |\n\n" +
		"`[[code]]`\n\n```\n[[fenced]]\n```\n\n<div>[[html]]</div>\n"
	doc := parseBody([]byte(body))
	var got []string
	for _, l := range doc.links {
		got = append(got, fmt.Sprintf("%s|%s|%s|%q|%v|%v|%v|%q", l.target, l.heading, l.block, l.text, l.hasText, l.embed, l.inTable, body[l.start:l.stop]))
	}
	want := []string{
		`20261203T155100123Z|||""|false|false|false|"20261203T155100123Z"`,
		`id|Cause||"old text"|true|false|false|"old text"`,
		`x|Heading#Sub||""|false|false|false|"x#Heading#Sub"`,
		`x||b1|"t"|true|false|false|"t"`,
		`pic.png|||""|false|true|false|"pic.png"`,
		`|Local||""|false|false|false|"#Local"`,
		`desktop/summaries/daily/2026/12/2026-12-03|||""|false|false|false|"desktop/summaries/daily/2026/12/2026-12-03"`,
		`tid|||"Title here"|true|false|true|"Title here"`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("links:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestParseTags(t *testing.T) {
	body := "#start a#problem and #ok, https://e.com/p#frag #1984 #y1984 #a/b #Steam/Icons (#paren)\n" +
		"\t#tabbed #ünïcode\n\n`#code`\n\n```\n#fenced\n```\n\n# Heading #inhead\n"
	got := strings.Join(parseBody([]byte(body)).tags, " ")
	if want := "start ok y1984 a/b Steam/Icons tabbed ünïcode inhead"; got != want {
		t.Errorf("tags = %q, want %q", got, want)
	}
}

func TestParseHeadingsAndBlocks(t *testing.T) {
	doc := parseBody([]byte("# Cause\n\nA paragraph. ^b1\n\n## Fix *now*\n\n- item ^nope\n\nlast line\nends here ^b-2\n"))
	if got := strings.Join(doc.headings, "|"); got != "Cause|Fix *now*" {
		t.Errorf("headings = %q", got)
	}
	if got := strings.Join(doc.blocks, "|"); got != "b1|nope|b-2" {
		t.Errorf("blocks = %q", got)
	}
}

func TestSpliceLinkTexts(t *testing.T) {
	body := "A  [[a]] , [[b|old]] and [[c#Cause]]  **kept**\n\n| x |\n|---|\n| [[d]] |\n| [[e\\|old]] |\n"
	doc := parseBody([]byte(body))
	var edits []textEdit
	for i, l := range doc.links {
		edits = append(edits, textEdit{l, fmt.Sprintf("T%d", i)})
	}
	got := string(spliceLinkTexts([]byte(body), edits))
	want := "A  [[a|T0]] , [[b|T1]] and [[c#Cause|T2]]  **kept**\n\n| x |\n|---|\n| [[d\\|T3]] |\n| [[e\\|T4]] |\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
