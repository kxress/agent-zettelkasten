package main

import (
	"strings"
	"testing"
)

func TestOrderTags(t *testing.T) {
	got := strings.Join(orderTags([]string{"problem", "steam", "Decision", "problem", "steam"}), ",")
	if got != "decision,problem,steam" {
		t.Errorf("got %s", got)
	}
}

func TestNewTags(t *testing.T) {
	if got, err := newTags([]string{"problem", "DECISION"}); err != nil || strings.Join(got, ",") != "decision,problem" {
		t.Errorf("%v %v", got, err)
	}
	if _, err := newTags(nil); err == nil || !strings.Contains(err.Error(), "a choice and its reason") {
		t.Errorf("no tag: %v", err)
	}
	if _, err := newTags([]string{"decision", "steam"}); err == nil || !strings.Contains(err.Error(), "#steam") || !strings.Contains(err.Error(), "progress") {
		t.Errorf("subject: %v", err)
	}
}

func TestTagForms(t *testing.T) {
	for _, header := range []string{
		"tags: decision, problem\n",
		"tags:\n  - problem\n  - decision\n",
		"tags: [problem, decision, problem]\n",
	} {
		fm, issues := parseFrontMatter(header)
		out, _ := fm.render()
		if len(issues) > 0 || !strings.Contains(out, "tags: [decision, problem]\n") {
			t.Errorf("%q: %v\n%s", header, issues, out)
		}
	}
	if _, issues := parseFrontMatter("tags: {kind: decision}\n"); len(issues) != 1 || issues[0].message != "`tags` must be a list of names" {
		t.Errorf("mapping: %v", issues)
	}
}

func TestZettelTagIssues(t *testing.T) {
	if got := zettelTagIssues(frontMatter{tags: []string{"decision", "steam"}}); len(got) != 1 || !strings.Contains(got[0].message, "#steam") {
		t.Errorf("subject: %v", got)
	}
	if got := zettelTagIssues(frontMatter{}); len(got) != 1 {
		t.Errorf("none: %v", got)
	}
}

func TestConvertOld(t *testing.T) {
	body := "Chose x. #decision #checkpoint #steam\n"
	fm, rest, _, _ := splitNote("summary: Picked x\n---\n\n" + body)
	fm = convertOld(fm, rest)
	out, _ := fm.render()
	if rest != body || out != "---\ndescription: Picked x\ntags: [decision, progress]\n---\n" {
		t.Errorf("%q\n%s", rest, out)
	}
}
