package main

import (
	"path/filepath"
	"testing"
)

func TestNormalizeRemote(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/kxress/steam-twill.git":        "github.com/kxress/steam-twill",
		"https://user:tok@GitHub.com:443/kxress/Repo.git/": "github.com/kxress/Repo",
		"git@github.com:kxress/steam-twill.git":            "github.com/kxress/steam-twill",
		"ssh://git@forgejo.dev.kress.wtf:2222/kress/x":     "forgejo.dev.kress.wtf/kress/x",
		"ssh://forgejo.dev.kress.wtf/kress/x.git":          "forgejo.dev.kress.wtf/kress/x",
		"Host.Example:team/proj":                           "host.example/team/proj",
		"https://host/a/b@c.git":                           "host/a/b%40c",
		"/srv/git/x.git":                                   "srv/git/x",
		`C:\repos\x`:                                       "C:/repos/x",
		"file:///srv/git/x.git":                            "srv/git/x",
	} {
		if got := normalizeRemote(in); got != want {
			t.Errorf("normalizeRemote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseRepo(t *testing.T) {
	for in, want := range map[string][2]string{
		"github.com/kxress/x@main":         {"github.com/kxress/x", "main"},
		"github.com/kxress/x@feature@v2":   {"github.com/kxress/x", "feature@v2"},
		"github.com/kxress/x":              {"github.com/kxress/x", ""},
		"host/a/b%40c@topic/steam-sidebar": {"host/a/b%40c", "topic/steam-sidebar"},
	} {
		if r, b := parseRepo(in); r != want[0] || b != want[1] {
			t.Errorf("parseRepo(%q) = %q, %q", in, r, b)
		}
	}
}

func TestCurrentRepo(t *testing.T) {
	dir := t.TempDir()
	if got := currentRepo(dir); got != "" {
		t.Errorf("outside a repository: %q", got)
	}
	repo := filepath.Join(dir, "r")
	if _, err := runGit(dir, "init", "--quiet", "-b", "steam@theme", repo); err != nil {
		t.Fatal(err)
	}
	if got := currentRepo(repo); got != "" {
		t.Errorf("without remotes: %q", got)
	}
	for _, args := range [][]string{
		{"remote", "add", "fork", "https://example.com/me/fork.git"},
		{"remote", "add", "origin", "git@GitHub.com:kxress/steam-twill.git"},
	} {
		if _, err := runGit(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	if got := currentRepo(filepath.Join(repo)); got != "github.com/kxress/steam-twill@steam@theme" {
		t.Errorf("origin on an unborn branch: %q", got)
	}
	if _, err := runGit(repo, "remote", "remove", "origin"); err != nil {
		t.Fatal(err)
	}
	if _, err := runGit(repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := runGit(repo, "checkout", "--quiet", "--detach"); err != nil {
		t.Fatal(err)
	}
	if got := currentRepo(repo); got != "example.com/me/fork" {
		t.Errorf("first remote, detached: %q", got)
	}
}
