package main

import (
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	a := indexArchive(t)
	if cfg, problems := a.loadConfig(); problems != nil || cfg.Lint.Tags != nil {
		t.Errorf("no file: %v %v", cfg, problems)
	}
	writeRel(t, a, configFile, "keys = [\"publish\"]\n[lint]\ntags = [\"steam\"]\nmetadata = [\"ticket\"]\nlinks = true\n")
	if cfg, problems := a.loadConfig(); problems != nil || len(*cfg.Lint.Tags) != 1 || !cfg.Lint.Links || cfg.Keys[0] != "publish" {
		t.Errorf("valid: %v %v", cfg, problems)
	}
	writeRel(t, a, configFile, "[lint]\ntitle = [\"x\"]\nfoo = 1\n")
	cfg, problems := a.loadConfig()
	if cfg.Lint.Tags != nil || strings.Join(problems, "\n") != "zettel.toml: `title` is a strict field the CLI checks, not a lint rule\nzettel.toml: unknown key `lint.foo`" {
		t.Errorf("invalid: %q", problems)
	}
	writeRel(t, a, configFile, "[lint\n")
	if _, problems := a.loadConfig(); len(problems) != 1 {
		t.Errorf("syntax: %q", problems)
	}
}

func TestHashtagAllowed(t *testing.T) {
	r := lintRules{Tags: &[]string{"steam", "#SSH"}}
	for tag, want := range map[string]bool{"steam": true, "Steam/Icons": true, "steamdeck": false, "ssh/keys": true, "Decision": true, "git": false} {
		if r.hashtagAllowed(tag) != want {
			t.Errorf("%s: want %v", tag, want)
		}
	}
	if !(lintRules{}).hashtagAllowed("anything") {
		t.Error("no rule must allow everything")
	}
}

func TestCheckLint(t *testing.T) {
	a := indexArchive(t)
	fm := desc("A")
	fm.blocks = []block{{key: "metadata", text: "metadata:\n  ticket: 1\n  owner: me\n"}, {key: "publish", text: "publish: true\n"}, {key: "draft", text: "draft: yes\n"}}
	fm.tags = []string{"decision", "steam"}
	a.scope(inbox).create(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), fm, "#steam/icons #git #problem [[nowhere]]")
	problems, _, _ := a.check()
	without := strings.Join(problems, "\n")
	if strings.Contains(without, "#git") || strings.Contains(without, "nowhere") || !strings.Contains(without, "unknown key `publish`") {
		t.Errorf("without zettel.toml:\n%s", without)
	}
	writeRel(t, a, configFile, "keys = [\"publish\"]\n[lint]\ntags = [\"steam\"]\nmetadata = [\"ticket\"]\nlinks = true\n")
	problems, _, _ = a.check()
	got := strings.Join(problems, "\n")
	for _, want := range []string{
		"tag `steam` is not in the tag set",
		"unknown key `draft`",
		"hashtag #git is not in the zettel.toml `tags` rule",
		"metadata key `owner` is not in the zettel.toml `metadata` rule",
		"[[nowhere]] links to no file",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, bad := range []string{"#steam/icons is", "#problem is", "`publish`", "`ticket`"} {
		if strings.Contains(got, bad) {
			t.Errorf("reported %q:\n%s", bad, got)
		}
	}
}
