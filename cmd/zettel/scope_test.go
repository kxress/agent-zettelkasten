package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScopesFromTopLevelFolders(t *testing.T) {
	a := userArchive(t.TempDir())
	for _, dir := range []string{"desktop", "agent.cli_2", "zettels", "summaries", "Bad Name", "-dash", ".obsidian"} {
		write(t, filepath.Join(a.dir, dir, "keep"), "")
	}
	write(t, filepath.Join(a.dir, "README.md"), "a file, not a scope")
	scopes, problems, err := a.scopes()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range scopes {
		names = append(names, s.name)
	}
	if got := strings.Join(names, " "); got != "inbox agent.cli_2 desktop" {
		t.Errorf("scopes = %q", got)
	}
	got := strings.Join(problems, "\n")
	for _, want := range []string{"-dash/: not a project", "Bad Name/: not a project", "summaries/: a v0.3 layout", "zettels/: a v0.3 layout"} {
		if !strings.Contains(got, want) {
			t.Errorf("problems lack %q:\n%s", want, got)
		}
	}
	if len(problems) != 4 {
		t.Errorf("want 4 problems, got:\n%s", got)
	}
}

func TestValidProject(t *testing.T) {
	for name, ok := range map[string]bool{"desktop": true, "a": true, "0x.y_z-1": true, "inbox": false, "topics": false, "Desktop": false, "_x": false, "a b": false, "": false} {
		if err := validProject(name); (err == nil) != ok {
			t.Errorf("validProject(%q) = %v", name, err)
		}
	}
}

func TestScopesKeepTheirOwnNotesAndSummaries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "zk")
	if err := initArchive(dir, ""); err != nil {
		t.Fatal(err)
	}
	a := userArchive(dir)
	day := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	if _, err := a.scope(inbox).create(day, desc("Inbox note"), "Body"); err != nil {
		t.Fatal(err)
	}
	path, err := a.scope("desktop").create(day, desc("Project note"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(a.dir, "desktop", "zettels", "2026", "11", "30"); filepath.Dir(path) != want {
		t.Errorf("project note at %s", path)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	due, err := a.due(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 2 { // one daily summary per scope; months follow once days exist
		t.Fatalf("due = %v", due)
	}
	n, err := summarizeWith(t, a, now, &fakeModel{})
	if err != nil || n != 4 { // a daily and a monthly summary per scope
		t.Fatalf("summarize = %d, %v", n, err)
	}
	for _, scope := range []string{"inbox", "desktop"} {
		if got := read(t, a, scope+"/summaries/daily/2026/11/2026-11-30.md"); strings.Count(got, "- [[") != 1 {
			t.Errorf("%s summary lists other scopes' notes:\n%s", scope, got)
		}
	}
	problems, notes, err := a.check()
	if err != nil || len(problems) > 0 || notes != 2 {
		t.Errorf("check = %v, %d notes, %v", problems, notes, err)
	}
}

func TestInboxTopicsAreReportedNotRefused(t *testing.T) {
	a := userArchive(t.TempDir())
	write(t, filepath.Join(a.dir, "inbox", "topics", "steam.md"), "# Steam\n")
	write(t, filepath.Join(a.dir, "desktop", "topics", "steam.md"), "# Steam\n")
	problems, _, err := a.check()
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "inbox/topics/steam.md: a topic in the inbox") {
		t.Errorf("problems = %q", problems)
	}
}
