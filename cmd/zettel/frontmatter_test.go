package main

import (
	"strings"
	"testing"
)

func roundTrip(t *testing.T, note string) (frontMatter, string, []fmIssue, string) {
	t.Helper()
	fm, body, issues, ok := splitNote(note)
	if !ok {
		t.Fatalf("no front matter in %q", note)
	}
	out, err := fm.render()
	if err != nil {
		t.Fatal(err)
	}
	return fm, body, issues, out
}

func TestFrontMatterOrderAndKeptBlocks(t *testing.T) {
	note := "---\r\n" +
		"cssclasses: [wide]\r\n" +
		"metadata:\r\n" +
		"  # where it came from\r\n" +
		"  ticket: 42\r\n" +
		"  source: {kind: interview}\r\n" +
		"repo: github.com/kxress/steam-twill@steam-theme\r\n" +
		"tags: [problem, discovery]\r\n" +
		"publish: true\r\n" +
		"description: Steam's menus are override-redirect windows\r\n" +
		"title: picom blur hides Steam's popup menus\r\n" +
		"---\r\n\r\nBody #steam\r\n"
	fm, body, issues, out := roundTrip(t, note)
	if len(issues) > 0 {
		t.Errorf("issues = %v", issues)
	}
	want := "---\n" +
		"title: picom blur hides Steam's popup menus\n" +
		"description: Steam's menus are override-redirect windows\n" +
		"tags: [discovery, problem]\n" +
		"repo: github.com/kxress/steam-twill@steam-theme\n" +
		"metadata:\n" +
		"  # where it came from\n" +
		"  ticket: 42\n" +
		"  source: {kind: interview}\n" +
		"cssclasses: [wide]\n" +
		"publish: true\n" +
		"---\n"
	if out != want {
		t.Errorf("render:\n%s\nwant:\n%s", out, want)
	}
	if body != "\nBody #steam\n" {
		t.Errorf("body = %q", body)
	}
	if u := fm.unknownKeys(nil); len(u) != 1 || u[0].key != "publish" {
		t.Errorf("unknown = %v", u)
	}
	if u := fm.unknownKeys([]string{"publish"}); len(u) != 0 {
		t.Errorf("zettel.toml keys still unknown: %v", u)
	}
}

func TestFrontMatterQuotesWhatYAMLNeeds(t *testing.T) {
	fm := frontMatter{title: "Fix: use x", description: "#1 cause is `a: b` — " + strings.Repeat("long ", 40), tags: []string{"decision"}}
	out, err := fm.render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "\n") != 5 {
		t.Errorf("a value spans lines:\n%s", out)
	}
	back, _, issues, ok := splitNote(out + "body\n")
	if !ok || len(issues) > 0 || back.title != fm.title || back.description != fm.description {
		t.Errorf("round trip lost values: %+v %v\n%s", back, issues, out)
	}
}

func TestFrontMatterInvalidYAMLReadsPlainLines(t *testing.T) {
	fm, _, _, out := roundTrip(t, "---\ntitle: Fix: use x\ndescription: a: b: c\ntags: [decision]\n---\nBody\n")
	if fm.title != "Fix: use x" || fm.description != "a: b: c" {
		t.Errorf("title %q, description %q", fm.title, fm.description)
	}
	if !strings.Contains(out, "title: 'Fix: use x'\n") && !strings.Contains(out, "title: \"Fix: use x\"\n") {
		t.Errorf("title not quoted:\n%s", out)
	}
}

func TestFrontMatterRepeatedKeys(t *testing.T) {
	fm, _, issues, out := roundTrip(t, "---\ntitle: Old\ntags: [problem]\nmetadata:\n  a: 1\ntitle: New\ntags:\n  - decision\nmetadata:\n  b: 2\n---\n")
	if fm.title != "New" || strings.Join(fm.tags, ",") != "problem,decision" {
		t.Errorf("title %q, tags %v", fm.title, fm.tags)
	}
	var keys []string
	for _, i := range issues {
		keys = append(keys, i.key)
	}
	if strings.Join(keys, ",") != "title,tags,metadata" {
		t.Errorf("issues = %v", issues)
	}
	if strings.Count(out, "metadata:") != 2 {
		t.Errorf("repeated metadata not kept as written:\n%s", out)
	}
}

func TestFrontMatterTagForms(t *testing.T) {
	for in, want := range map[string]string{
		"tags: [decision, problem]":     "decision,problem",
		"tags: decision, problem":       "decision,problem",
		"tags: decision":                "decision",
		"tags:\n  - decision\n  - idea": "decision,idea",
		"tags: '#question'":             "question",
		"tags:":                         "",
	} {
		fm, _, issues, _ := splitNote("---\n" + in + "\n---\n")
		if got := strings.Join(fm.tags, ","); got != want || len(issues) > 0 {
			t.Errorf("%q: tags %q, issues %v", in, got, issues)
		}
	}
}

func TestOldHeader(t *testing.T) {
	fm, body, _, out := roundTrip(t, "summary: picom blur hides menus\n---\n\nBody #problem\n")
	if !fm.old || fm.description != "picom blur hides menus" || body != "Body #problem\n" {
		t.Errorf("fm %+v body %q", fm, body)
	}
	if out != "---\ndescription: picom blur hides menus\n---\n" {
		t.Errorf("render = %q", out)
	}
}

func TestNoFrontMatter(t *testing.T) {
	for _, note := range []string{"# Topic\n", "---\ntitle: x\nno closing fence\n", "summary: x\nnot a fence\n"} {
		if _, _, _, ok := splitNote(note); ok {
			t.Errorf("%q read as front matter", note)
		}
	}
}

func TestEmptyFrontMatter(t *testing.T) {
	fm, body, issues, ok := splitNote("---\n---\nBody\n")
	if !ok || body != "Body\n" || len(issues) > 0 || len(fm.blocks) > 0 {
		t.Errorf("ok %v body %q issues %v", ok, body, issues)
	}
}

func desc(s string) frontMatter {
	return frontMatter{title: s, description: s, tags: []string{"progress"}}
}

func descOnly(s string) frontMatter {
	return frontMatter{description: s, tags: []string{"progress"}}
}

func TestMetadataFlags(t *testing.T) {
	b, err := metadataBlock([]string{"ticket=42", "source.kind=interview", "source.when=2026-12-03", "labels=[a, b]", "ok=true", "note=Fix: use x", "ticket=43", "empty="})
	if err != nil {
		t.Fatal(err)
	}
	want := "metadata:\n" +
		"  ticket: 43\n" +
		"  source:\n" +
		"    kind: interview\n" +
		"    when: 2026-12-03\n" +
		"  labels: [a, b]\n" +
		"  ok: true\n" +
		"  note: 'Fix: use x'\n" +
		"  empty:\n"
	if b.text != want {
		t.Errorf("block:\n%s\nwant:\n%s", b.text, want)
	}
	for _, bad := range [][]string{{"novalue"}, {"a.=1"}, {"a=1", "a.b=2"}, {"a=[1"}} {
		if _, err := metadataBlock(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if b, err := metadataBlock(nil); err != nil || b.text != "" {
		t.Errorf("no flags: %q, %v", b.text, err)
	}
}

func TestMetadataMustBeAMapping(t *testing.T) {
	for in, bad := range map[string]bool{
		"metadata:\n  a: 1\n": false,
		"metadata:\n":         false,
		"metadata: [a, b]\n":  true,
		"metadata: text\n":    true,
		"metadata: {a: [\n":   true,
	} {
		fm, _, _, _ := splitNote("---\n" + in + "---\n")
		if got := len(fm.metadataIssues()) > 0; got != bad {
			t.Errorf("%q: issue %v", in, got)
		}
	}
}

func TestTextIssues(t *testing.T) {
	reports, warnings := descOnly("d").textIssues(true)
	if len(reports) != 1 || reports[0].message != "no `title`" || len(warnings) != 0 {
		t.Errorf("missing title: %v %v", reports, warnings)
	}
	if reports, _ := descOnly("d").textIssues(false); len(reports) != 0 {
		t.Errorf("title not needed: %v", reports)
	}
	fm := frontMatter{title: strings.Repeat("é", 95), description: strings.Repeat("d", 200)}
	if reports, warnings := fm.textIssues(true); len(reports) != 0 || len(warnings) != 1 || warnings[0].message != "the title is 95 characters, over 80" {
		t.Errorf("long title: %v %v", reports, warnings)
	}
}

func TestQuotedTitle(t *testing.T) {
	out, _ := frontMatter{title: "#decision: keep master", description: "d"}.render()
	fm, _, issues, _ := splitNote(out + "\nBody\n")
	if fm.title != "#decision: keep master" || len(issues) > 0 {
		t.Errorf("%q %v\n%s", fm.title, issues, out)
	}
}
