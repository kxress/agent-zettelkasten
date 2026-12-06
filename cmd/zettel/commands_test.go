package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitWorld is a project world whose archive is a Git repository.
func gitWorld(t *testing.T) projectWorld {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	w := newWorld(t)
	if err := initArchive(w.a.dir, ""); err != nil {
		t.Fatal(err)
	}
	return w
}

func capture(t *testing.T) (out, errs *strings.Builder) {
	t.Helper()
	out, errs = &strings.Builder{}, &strings.Builder{}
	oldOut, oldErr := stdout, stderr
	stdout, stderr = out, errs
	t.Cleanup(func() { stdout, stderr = oldOut, oldErr })
	return out, errs
}

func bodyFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "body.md")
	write(t, p, body)
	return p
}

func newArgs(t *testing.T, title string, extra ...string) []string {
	return append([]string{"--title", title, "--description", title + " described", "--tag", "progress", "--file", bodyFile(t, "Body of "+title)}, extra...)
}

func TestNewCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", []string{"github.com/kxress/steam-*"})
	repo := gitRepo(t, filepath.Join(w.work, "steam-twill"), "main", "origin=https://github.com/kxress/steam-twill.git")

	out, errs := capture(t)
	if err := newNote(w.a, repo, newArgs(t, "Mapped")); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimSpace(out.String())
	if !filepath.IsAbs(path) || !strings.HasPrefix(w.a.rel(path), "desktop/zettels/") {
		t.Errorf("path %q", path)
	}
	if !strings.Contains(errs.String(), "→ desktop (github.com/kxress/steam-twill@main matches github.com/kxress/steam-*)") {
		t.Errorf("stderr %q", errs)
	}
	if got := read(t, w.a, w.a.rel(path)); !strings.Contains(got, "repo: github.com/kxress/steam-twill@main\n") {
		t.Errorf("note %q", got)
	}
	if status, _ := w.a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}

	// Sent to the inbox from a mapped repository: no repo key.
	out.Reset()
	if err := newNote(w.a, repo, newArgs(t, "Sent", "--project", "inbox")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, w.a, w.a.rel(strings.TrimSpace(out.String()))); strings.Contains(got, "repo:") {
		t.Errorf("sent note has repo: %q", got)
	}

	// Unknown project: nothing written.
	out.Reset()
	err := newNote(w.a, repo, newArgs(t, "Typo", "--project", "desktp"))
	if err == nil || !strings.Contains(err.Error(), "desktop") || out.Len() != 0 {
		t.Errorf("typo: %v %q", err, out)
	}

	// Unmapped repository: inbox, with the repo key and a suggestion.
	other := gitRepo(t, filepath.Join(t.TempDir(), "scratch"), "main", "origin=git@example.com:me/scratch.git")
	out.Reset()
	errs.Reset()
	if err := newNote(w.a, other, newArgs(t, "Unmapped")); err != nil {
		t.Fatal(err)
	}
	path = strings.TrimSpace(out.String())
	if !strings.HasPrefix(w.a.rel(path), "inbox/") || !strings.Contains(errs.String(), "file it: zettel file scratch") {
		t.Errorf("unmapped: %s %q", path, errs)
	}
	if got := read(t, w.a, w.a.rel(path)); !strings.Contains(got, "repo: example.com/me/scratch@main") {
		t.Errorf("unmapped note %q", got)
	}

	// Another project from an unmapped repository keeps the repo key.
	out.Reset()
	if err := newNote(w.a, other, newArgs(t, "Elsewhere", "--project", "desktop")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, w.a, w.a.rel(strings.TrimSpace(out.String()))); !strings.Contains(got, "repo: example.com/me/scratch@main") {
		t.Errorf("elsewhere %q", got)
	}

	// Invocation mistakes fail.
	for _, args := range [][]string{
		{"--title", "x", "--description", "y", "--file", bodyFile(t, "b")},
		{"--title", "x", "--description", "y", "--tag", "steam", "--file", bodyFile(t, "b")},
		{"--title", "", "--description", "y", "--tag", "idea", "--file", bodyFile(t, "b")},
	} {
		if err := newNote(w.a, other, args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestIDsUniqueAcrossScopes(t *testing.T) {
	a := userArchive(t.TempDir())
	at := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	p1, err := a.scope("desktop").create(at, desc("One"), "x")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := a.scope(inbox).create(at, desc("Two"), "x")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) == filepath.Base(p2) {
		t.Errorf("same ID: %s %s", p1, p2)
	}
}

func TestParseDates(t *testing.T) {
	day := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006-01-02", s, time.Local)
		return d
	}
	for _, c := range []struct {
		in       string
		from, to time.Time
	}{
		{"2026-12-03", day("2026-12-03"), day("2026-12-04")},
		{"2026-12", day("2026-12-01"), day("2027-01-01")},
		{"2026", day("2026-01-01"), day("2027-01-01")},
		{"2026-12-01..2026-12-05", day("2026-12-01"), day("2026-12-06")},
		{"2026-11..", day("2026-11-01"), time.Time{}},
		{"..2026", time.Time{}, day("2027-01-01")},
	} {
		from, to, err := parseDates(c.in)
		if err != nil || !from.Equal(c.from) || !to.Equal(c.to) {
			t.Errorf("%s: %v %v %v", c.in, from, to, err)
		}
	}
	for _, bad := range []string{"yesterday", "..", "2026-13"} {
		if _, _, err := parseDates(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestSplitRepoArg(t *testing.T) {
	for in, want := range map[string][2]string{
		"github.com/kxress/dotfiles@steam-*":    {"github.com/kxress/dotfiles", "steam-*"},
		"git@github.com:kxress/x.git@feat/a":    {"git@github.com:kxress/x.git", "feat/a"},
		"https://u@github.com/kxress/x":         {"https://u@github.com/kxress/x", ""},
		"ssh://git@github.com:22/kxress/x@main": {"ssh://git@github.com:22/kxress/x", "main"},
	} {
		if r, b := splitRepoArg(in); r != want[0] || b != want[1] {
			t.Errorf("%s: %s %s", in, r, b)
		}
	}
}

func findOut(t *testing.T, w projectWorld, dir string, args ...string) string {
	t.Helper()
	out, _ := capture(t)
	if err := find(w.a, dir, args); err != nil {
		t.Fatalf("find %q: %v", args, err)
	}
	return out.String()
}

func TestFindCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", nil, w.work)
	d := w.a.scope("desktop")
	at := func(day int) time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }
	picom := desc("picom blur hides menus")
	picom.blocks = []block{{key: "metadata", text: "metadata:\n  component: [picom, steam]\n"}}
	picom.repo = "github.com/kxress/steam-twill@main"
	pp, _ := d.create(at(3), picom, "Excluding by class_g fixed it. #steam/menus")
	d.create(at(5), desc("conky sidebar font"), "See [["+strings.TrimSuffix(filepath.Base(pp), ".md")+"]].")
	w.a.scope(inbox).create(at(4), desc("inbox only"), "elsewhere")

	got := findOut(t, w, w.work)
	if !strings.HasPrefix(got, "archive: "+w.a.dir+"\nscope: desktop\n") || strings.Contains(got, "inbox only") {
		t.Errorf("listing %q", got)
	}
	if strings.Index(got, "conky") > strings.Index(got, "picom") {
		t.Errorf("not newest first: %q", got)
	}
	if got := findOut(t, w, w.work, "--tag", "steam"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("tag %q", got)
	}
	if got := findOut(t, w, w.work, "--date", "2026-12-05"); strings.Contains(got, "picom") || !strings.Contains(got, "conky") {
		t.Errorf("date %q", got)
	}
	if got := findOut(t, w, w.work, "--meta", "component=steam"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("meta %q", got)
	}
	if got := findOut(t, w, w.work, "--links-to", w.a.rel(pp)); strings.Contains(got, "picom blur") || !strings.Contains(got, "conky") {
		t.Errorf("links-to %q", got)
	}
	if got := findOut(t, w, w.work, "--repo", "github.com/kxress/steam-*"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("repo %q", got)
	}
	if got := findOut(t, w, w.work, "--all"); !strings.Contains(got, "inbox only") || !strings.Contains(got, "scope: every scope\n") {
		t.Errorf("all %q", got)
	}
	got = findOut(t, w, w.work, "menus", "--tag", "progress", `"class_g"`)
	if !strings.Contains(got, `query: ranked by menus, exact "class_g"`) || !strings.Contains(got, "picom") || strings.Contains(got, "conky") || !strings.Contains(got, "class_g") {
		t.Errorf("query %q", got)
	}
	// A folder in no project searches every scope and says so.
	if got := findOut(t, w, t.TempDir()); !strings.Contains(got, "as this folder is in no project") || !strings.Contains(got, "inbox only") {
		t.Errorf("no project %q", got)
	}
	capture(t)
	if err := find(w.a, w.work, []string{"20991231T000000000Z"}); err == nil {
		t.Error("unknown ID accepted")
	}
	if err := find(w.a, w.work, []string{"--date", "soon"}); err == nil {
		t.Error("bad date accepted")
	}
}

func TestWhereCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", []string{"github.com/kxress/steam-*"}, w.work)
	fm := desc("picom")
	fm.blocks = []block{{key: "metadata", text: "metadata:\n  component: picom\n"}}
	w.a.scope("desktop").create(time.Now(), fm, "#steam #steam #picom")
	write(t, filepath.Join(w.a.dir, "desktop/summaries/monthly/2026/2026-11.md"), "x\n")
	write(t, filepath.Join(w.a.dir, configFile), "[lint]\ntags = [\"steam\"]\n")
	out, errs := capture(t)
	if err := whereCmd(w.a, w.work, nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"scope: desktop (", "repos: github.com/kxress/steam-*", "paths on this machine: ", "latest monthly summary: desktop/summaries/monthly/2026/2026-11.md",
		"latest notes:", "decision", "hashtags in use: #", "#steam (1)", "metadata keys in use: component (1)", "hashtags: the tag set and steam"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	out.Reset()
	if err := whereCmd(w.a, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "scope: inbox") || !strings.Contains(errs.String(), "file it: zettel file") {
		t.Errorf("unmapped %q %q", out, errs)
	}
}

func TestFileCommand(t *testing.T) {
	w := gitWorld(t)
	icons := gitRepo(t, filepath.Join(w.work, "steam-icons"), "main", "origin=https://github.com/kxress/steam-icons")
	capture(t)
	for i := range 3 {
		if err := newNote(w.a, icons, newArgs(t, "Icon note "+string(rune('a'+i)))); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := capture(t)
	if err := fileCmd(w.a, icons, []string{"desktop"}); err != nil {
		t.Fatal(err)
	}
	cfg, _ := w.a.scope("desktop").loadProject()
	if len(cfg.repos) != 1 || cfg.repos[0] != "github.com/kxress/steam-icons" {
		t.Errorf("repos %v", cfg.repos)
	}
	if n := w.a.scope("desktop").count(); n != 3 || w.a.scope(inbox).count() != 0 || strings.Count(out.String(), "moved ") != 3 {
		t.Errorf("filed %d: %s", n, out)
	}
	if status, _ := w.a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}

	// Moved between projects; notes stay.
	if err := fileCmd(w.a, w.work, []string{"steam", "https://github.com/kxress/steam-icons.git"}); err != nil {
		t.Fatal(err)
	}
	cfg, _ = w.a.scope("desktop").loadProject()
	steam, _ := w.a.scope("steam").loadProject()
	if len(cfg.repos) != 0 || len(steam.repos) != 1 || w.a.scope("desktop").count() != 3 {
		t.Errorf("moved: %v %v", cfg.repos, steam.repos)
	}

	// Some branches only, and kept in the inbox.
	dot := gitRepo(t, filepath.Join(w.work, "dotfiles"), "steam-theme", "origin=git@github.com:kxress/dotfiles.git")
	if err := fileCmd(w.a, dot, []string{"desktop", "@steam-*"}); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = w.a.scope("desktop").loadProject(); len(cfg.repos) != 1 || cfg.repos[0] != "github.com/kxress/dotfiles@steam-*" {
		t.Errorf("branch: %v", cfg.repos)
	}
	scratch := gitRepo(t, filepath.Join(w.work, "scratch"), "main", "origin=https://github.com/kxress/scratch")
	if err := fileCmd(w.a, scratch, []string{"inbox"}); err != nil {
		t.Fatal(err)
	}
	if r := w.resolve(t, scratch); r.scope.name != inbox || r.step != stepRepo {
		t.Errorf("kept: %s %d", r.scope.name, r.step)
	}

	// A folder goes to the local file; a likely typo warns.
	notes := filepath.Join(w.work, "notes")
	os.MkdirAll(notes, 0o755)
	_, errs := capture(t)
	if err := fileCmd(w.a, w.work, []string{"desktp", notes}); err != nil {
		t.Fatal(err)
	}
	if local, _ := w.a.scope("desktp").loadProject(); len(local.paths) != 1 || !strings.Contains(errs.String(), "desktop") {
		t.Errorf("path: %v %q", local.paths, errs)
	}
	if err := fileCmd(w.a, w.work, []string{"Bad Name"}); err == nil {
		t.Error("bad name accepted")
	}
}
