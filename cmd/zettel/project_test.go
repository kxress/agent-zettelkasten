package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMatchEntry(t *testing.T) {
	for _, c := range []struct {
		entry, remote, branch string
		want                  entryKind
	}{
		{"github.com/kxress/x", "github.com/kxress/x", "main", exactEntry},
		{"GitHub.com/kxress/x", "github.com/kxress/x", "", exactEntry},
		{"github.com/kxress/X", "github.com/kxress/x", "", noMatch},
		{"github.com/kxress/steam-*", "github.com/kxress/steam-icons", "", patternEntry},
		{"github.com/kxress/*", "github.com/kxress/a/b", "", noMatch},
		{"github.com/kxress/dotfiles@steam-*", "github.com/kxress/dotfiles", "steam-theme", branchEntry},
		{"github.com/kxress/dotfiles@steam-*", "github.com/kxress/dotfiles", "main", noMatch},
		{"github.com/kxress/dotfiles@steam-*", "github.com/kxress/dotfiles", "", noMatch},
		{"github.com/kxress/dotfiles@feat/*", "github.com/kxress/dotfiles", "feat/a/b", noMatch},
		{"github.com/kxress/a.b", "github.com/kxress/axb", "", noMatch},
	} {
		if got := matchEntry(c.entry, c.remote, c.branch); got != c.want {
			t.Errorf("%s vs %s@%s: %d, want %d", c.entry, c.remote, c.branch, got, c.want)
		}
	}
}

func TestProjectConfig(t *testing.T) {
	a := userArchive(t.TempDir())
	s := a.scope("desktop")
	if err := writeEntries(filepath.Join(s.dir, sharedConfig), "repos", []string{"github.com/b", "github.com/a", "github.com/b"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(s.dir, sharedConfig))
	if string(data) != "repos = [\n  \"github.com/a\",\n  \"github.com/b\",\n]\n" {
		t.Errorf("written %q", data)
	}
	// What a union merge of two machines' additions leaves.
	write(t, filepath.Join(s.dir, sharedConfig), "repos = [\n  \"github.com/a\",\n  \"github.com/c\",\n  \"github.com/a\",\n  \"github.com/b\",\n]\npaths = [\"/x\"]\nother = 1\n")
	write(t, filepath.Join(s.dir, localConfig), "paths = [\"/work\"]\nrepos = [\"github.com/z\"]\n")
	cfg, problems := s.loadProject()
	if !slices.Equal(cfg.repos, []string{"github.com/a", "github.com/b", "github.com/c"}) || !slices.Equal(cfg.paths, []string{"/work"}) {
		t.Errorf("%#v", cfg)
	}
	if len(problems) != 3 {
		t.Errorf("problems %q", problems)
	}
}

// gitRepo makes a repository with remotes, each `name=url`, on a branch.
func gitRepo(t *testing.T, dir, branch string, remotes ...string) string {
	t.Helper()
	if _, err := runGit(filepath.Dir(dir), "init", "--quiet", "-b", branch, dir); err != nil {
		t.Fatal(err)
	}
	for _, r := range remotes {
		name, url, _ := strings.Cut(r, "=")
		if _, err := runGit(dir, "remote", "add", name, url); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func commitEmpty(t *testing.T, dir string) {
	t.Helper()
	if _, err := runGit(dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
}

type projectWorld struct {
	a    archive
	work string
}

func newWorld(t *testing.T) projectWorld {
	t.Helper()
	root := t.TempDir()
	a := userArchive(filepath.Join(root, "archive"))
	os.MkdirAll(a.scope(inbox).dir, 0o755)
	work := filepath.Join(root, "work")
	os.MkdirAll(work, 0o755)
	return projectWorld{a, work}
}

func (w projectWorld) project(t *testing.T, name string, repos []string, paths ...string) {
	t.Helper()
	s := w.a.scope(name)
	if err := writeEntries(filepath.Join(s.dir, sharedConfig), "repos", repos); err != nil {
		t.Fatal(err)
	}
	if len(paths) > 0 {
		if err := writeEntries(filepath.Join(s.dir, localConfig), "paths", paths); err != nil {
			t.Fatal(err)
		}
	}
}

func (w projectWorld) resolve(t *testing.T, dir string) resolution {
	t.Helper()
	r, err := w.a.resolve(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestResolveRepositories(t *testing.T) {
	w := newWorld(t)
	w.project(t, "desktop", []string{"github.com/kxress/dotfiles@steam-*", "github.com/kxress/steam-*"})
	w.project(t, "dotfiles", []string{"github.com/kxress/dotfiles"})

	dot := gitRepo(t, filepath.Join(w.work, "dotfiles"), "steam-theme", "origin=git@github.com:kxress/dotfiles.git")
	r := w.resolve(t, dot)
	if r.scope.name != "desktop" || r.step != stepRepo || r.repoValue() != "github.com/kxress/dotfiles@steam-theme" {
		t.Errorf("branch entry: %s %d %q %s", r.scope.name, r.step, r.reason, r.repoValue())
	}
	commitEmpty(t, dot)
	other := filepath.Join(w.work, "dot-main")
	if _, err := runGit(dot, "worktree", "add", "--quiet", "-b", "main", other); err != nil {
		t.Fatal(err)
	}
	if r := w.resolve(t, other); r.scope.name != "dotfiles" {
		t.Errorf("other branch: %s", r.scope.name)
	}

	icons := gitRepo(t, filepath.Join(w.work, "steam-icons"), "main", "origin=https://github.com/kxress/steam-icons")
	if r := w.resolve(t, filepath.Join(icons)); r.scope.name != "desktop" || !strings.Contains(r.reason, "steam-*") {
		t.Errorf("pattern: %s %q", r.scope.name, r.reason)
	}

	// A bare repository's worktree, by its remote.
	bare := filepath.Join(w.work, "bare.git")
	if _, err := runGit(w.work, "init", "--quiet", "--bare", "-b", "main", bare); err != nil {
		t.Fatal(err)
	}
	runGit(bare, "remote", "add", "origin", "ssh://git@github.com:22/kxress/dotfiles.git")
	tmp := gitRepo(t, filepath.Join(w.work, "seed"), "main")
	commitEmpty(t, tmp)
	runGit(tmp, "push", "--quiet", bare, "main")
	wt := filepath.Join(w.work, "bare-wt")
	if _, err := runGit(bare, "worktree", "add", "--quiet", wt, "main"); err != nil {
		t.Fatal(err)
	}
	if r := w.resolve(t, wt); r.scope.name != "dotfiles" || comparablePath(r.repo.main) != comparablePath(bare) {
		t.Errorf("bare worktree: %s %s", r.scope.name, r.repo.main)
	}

	// Two projects claim one remote.
	w.project(t, "steam", []string{"github.com/kxress/dotfiles"})
	r = w.resolve(t, other)
	if r.scope.name != inbox || !strings.Contains(r.warning, "dotfiles and steam") {
		t.Errorf("claimed twice: %s %q", r.scope.name, r.warning)
	}
}

func TestResolvePaths(t *testing.T) {
	w := newWorld(t)
	outer := filepath.Join(w.work, "notes")
	inner := filepath.Join(outer, "deep")
	os.MkdirAll(filepath.Join(inner, "x"), 0o755)
	w.project(t, "outer", nil, outer)
	w.project(t, "inner", nil, inner)
	if r := w.resolve(t, filepath.Join(inner, "x")); r.scope.name != "inner" || r.step != stepPath {
		t.Errorf("nested: %s", r.scope.name)
	}
	if r := w.resolve(t, outer); r.scope.name != "outer" {
		t.Errorf("outer: %s", r.scope.name)
	}

	// A worktree elsewhere matches the main checkout's path.
	main := gitRepo(t, filepath.Join(outer, "repo"), "main")
	commitEmpty(t, main)
	wt := filepath.Join(w.work, "elsewhere")
	if _, err := runGit(main, "worktree", "add", "--quiet", "-b", "side", wt); err != nil {
		t.Fatal(err)
	}
	if r := w.resolve(t, wt); r.scope.name != "outer" {
		t.Errorf("worktree elsewhere: %s %d", r.scope.name, r.step)
	}

	// Inside the archive.
	os.MkdirAll(filepath.Join(w.a.dir, "outer", "zettels"), 0o755)
	if r := w.resolve(t, filepath.Join(w.a.dir, "outer", "zettels")); r.scope.name != "outer" || r.step != stepArchive {
		t.Errorf("inside: %s", r.scope.name)
	}
	if r := w.resolve(t, w.a.dir); r.scope.name != inbox || r.step != stepArchive {
		t.Errorf("root: %s", r.scope.name)
	}
	if r := w.resolve(t, w.work); r.scope.name != inbox || r.step != stepInbox {
		t.Errorf("nowhere: %s %d", r.scope.name, r.step)
	}
}

func TestProjectFlag(t *testing.T) {
	w := newWorld(t)
	w.project(t, "desktop", nil)
	if r, err := w.a.resolve(w.work, "inbox"); err != nil || r.scope.name != inbox {
		t.Errorf("inbox: %v", err)
	}
	_, err := w.a.resolve(w.work, "desktp")
	if err == nil || !strings.Contains(err.Error(), "desktop") {
		t.Errorf("typo: %v", err)
	}
	if _, warning, err := w.a.createProject("desktp"); err != nil || !strings.Contains(warning, "desktop") {
		t.Errorf("create: %q %v", warning, err)
	}
	if _, _, err := w.a.createProject("Bad Name"); err == nil {
		t.Error("bad name accepted")
	}
}

func TestSuggestions(t *testing.T) {
	w := newWorld(t)
	w.project(t, "desktop", nil)
	w.project(t, "steam", []string{"github.com/kxress/steam-cli"})
	gitRepo(t, filepath.Join(w.work, "steam-twill"), "main", "origin=https://github.com/kxress/steam-twill")
	w.project(t, "desktop", []string{"github.com/kxress/steam-twill"})
	icons := gitRepo(t, filepath.Join(w.work, "steam-twill-icons"), "main", "origin=https://github.com/kxress/steam-twill-icons")

	r := w.resolve(t, icons)
	got, name := w.a.suggest(r, icons, nil)
	if len(got) != 2 || got[0].project != "desktop" || got[1].project != "steam" || name != "steam-twill-icons" {
		t.Errorf("%v %s", got, name)
	}
	text := suggestionText(r, got, name)
	if !strings.Contains(text, "sibling steam-twill is in it") || !strings.HasSuffix(text, "zettel file desktop") {
		t.Error(text)
	}

	lone := gitRepo(t, filepath.Join(t.TempDir(), "Scratch_Pad"), "main", "origin=git@example.com:me/Scratch_Pad.git")
	r = w.resolve(t, lone)
	if got, name := w.a.suggest(r, lone, nil); len(got) != 0 || name != "scratch_pad" {
		t.Errorf("no candidate: %v %s", got, name)
	}

	// A project already holding notes from the repository.
	fm := desc("scratch")
	fm.repo = "example.com/me/Scratch_Pad@main"
	if _, err := w.a.scope("steam").create(time.Now(), fm, "body"); err != nil {
		t.Fatal(err)
	}
	ix := openTestIndex(t, w.a)
	if got, _ := w.a.suggest(r, lone, ix); len(got) != 1 || got[0].project != "steam" || got[0].why != "holds 1 of its notes" {
		t.Errorf("notes: %v", got)
	}

	// Kept in the inbox: resolved at the repository step, so no suggestions.
	w.project(t, inbox, []string{"example.com/me/Scratch_Pad"})
	r = w.resolve(t, lone)
	if got, _ := w.a.suggest(r, lone, nil); r.scope.name != inbox || r.step != stepRepo || got != nil {
		t.Errorf("kept: %d %v", r.step, got)
	}
}
