package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type fakeModel struct {
	calls []string
	fail  bool
}

func (f *fakeModel) run(prompt string) (string, error) {
	f.calls = append(f.calls, prompt)
	if f.fail {
		return "", errors.New("model down")
	}
	return "summary: Things happened\n\n- Did [[x]].\n\n#### Zettels\n- [[made]] `000000000000`\n", nil
}

func summarizeWith(t *testing.T, a archive, now time.Time, f *fakeModel) (int, error) {
	t.Helper()
	return a.summarize(now, f.run, func(string) {})
}

func TestBlobHashMatchesGit(t *testing.T) {
	dir := t.TempDir()
	for _, content := range []string{"summary: A\n---\n\nBody\n", "summary: A\r\n---\r\n\r\nBody\r\n"} {
		path := filepath.Join(dir, "x.md")
		write(t, path, strings.ReplaceAll(content, "\r\n", "\n"))
		want, err := runGit(dir, "hash-object", path)
		if err != nil {
			t.Fatal(err)
		}
		if got := blobHash([]byte(content)); got != strings.TrimSpace(want)[:12] {
			t.Errorf("%q: %s, git %s", content, got, want)
		}
	}
}

func TestSummaryLevels(t *testing.T) {
	a := userArchive(t.TempDir())
	if err := os.MkdirAll(a.gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureSetup(); err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	first, _ := a.scope(inbox).create(day, desc("First"), "Body")
	a.scope(inbox).create(day.Add(time.Hour), desc("Second"), "Body")
	a.scope(inbox).create(time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC), desc("Today"), "Body")

	// On December 4, November 30 and December 3 are closed; December and 2026 are not.
	now := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	due, err := a.due(now)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmtPeriods(due); got != "daily 2026-11-30,daily 2026-12-03" {
		t.Errorf("due = %s", got)
	}
	f := &fakeModel{}
	if n, err := summarizeWith(t, a, now, f); err != nil || n != 3 {
		t.Fatalf("wrote %d, %v", n, err)
	}
	daily := read(t, a, "inbox/summaries/daily/2026/11/2026-11-30.md")
	if !strings.HasPrefix(daily, "summary: Things happened\n---\n\n- Did [[x]].\n\n#### Zettels\n\n- [[20261130T100000000Z]] `") ||
		strings.Contains(daily, "[[made]]") || strings.Count(daily, "\n- [[") != 2 {
		t.Errorf("daily summary:\n%s", daily)
	}
	if !strings.Contains(f.calls[0], "=== [[20261130T110000000Z]]\n---\ntitle: Second\ndescription: Second\ntags: [progress]\n---") {
		t.Errorf("prompt:\n%s", f.calls[0])
	}
	monthly := read(t, a, "inbox/summaries/monthly/2026/2026-11.md")
	if !strings.Contains(monthly, "#### Days\n\n- [[2026-11-30]] `"+blobHash([]byte(daily))+"`\n") {
		t.Errorf("monthly summary:\n%s", monthly)
	}

	// Nothing changed: no model call.
	f = &fakeModel{}
	if n, _ := summarizeWith(t, a, now, f); n != 0 || len(f.calls) != 0 {
		t.Errorf("rebuilt %d with %d calls", n, len(f.calls))
	}

	// An edited note makes the day stale; the month follows because its child changed.
	write(t, first, "---\ntitle: First\ndescription: First, corrected\ntags: [progress]\n---\n\nBody\n")
	f = &fakeModel{}
	if n, err := summarizeWith(t, a, now, f); err != nil || n != 2 || len(f.calls) != 2 {
		t.Errorf("after edit: wrote %d with %d calls, %v", n, len(f.calls), err)
	}

	// The year closes: a yearly summary is built from the months.
	next := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	f = &fakeModel{}
	summarizeWith(t, a, next, f)
	if got := read(t, a, "inbox/summaries/yearly/2026.md"); !strings.Contains(got, "#### Months\n\n- [[2026-11]] `") || !strings.Contains(got, "- [[2026-12]] `") {
		t.Errorf("yearly summary:\n%s", got)
	}
	if problems, _, err := a.check(); err != nil || len(problems) > 0 {
		t.Errorf("check: %v %v", problems, err)
	}
}

func TestSummarizerFailureKeepsFiles(t *testing.T) {
	a := userArchive(t.TempDir())
	os.MkdirAll(a.gitDir, 0o755)
	day := time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC)
	a.scope(inbox).create(day, desc("Note"), "Body")
	now := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	f := &fakeModel{fail: true}
	if n, err := summarizeWith(t, a, now, f); err == nil || n != 0 {
		t.Fatalf("wrote %d, %v", n, err)
	}
	// The month was not attempted because its day failed.
	if len(f.calls) != 1 {
		t.Errorf("calls = %d", len(f.calls))
	}
	if _, err := os.Stat(a.scope(inbox).summaryPath(period{daily, day.Truncate(24 * time.Hour)})); err == nil {
		t.Error("a failed summary was written")
	}
	if due, _ := a.due(now); len(due) != 1 {
		t.Errorf("due after failure = %v", due)
	}
}

func TestSummaryRemovedWithItsNotes(t *testing.T) {
	a := userArchive(t.TempDir())
	os.MkdirAll(a.gitDir, 0o755)
	path, _ := a.scope(inbox).create(time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC), desc("Note"), "Body")
	now := time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC)
	summarizeWith(t, a, now, &fakeModel{})
	os.Remove(path)
	f := &fakeModel{}
	if n, err := summarizeWith(t, a, now, f); err != nil || n != 1 || len(f.calls) != 0 {
		t.Errorf("wrote %d with %d calls, %v", n, len(f.calls), err)
	}
	if _, err := os.Stat(a.scope(inbox).summaryPath(period{daily, time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)})); err == nil {
		t.Error("the summary of an empty day remains")
	}
}

func TestSplitCommand(t *testing.T) {
	got, err := splitCommand(defaultSummarizer)
	want := []string{"claude", "-p", "--safe-mode", "--tools", "", "--no-session-persistence", "--model", "haiku"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%q, %v", got, err)
	}
	if got, _ := splitCommand(`codex exec 'a b'`); !slices.Equal(got, []string{"codex", "exec", "a b"}) {
		t.Errorf("%q", got)
	}
	if _, err := splitCommand(`x "open`); err == nil {
		t.Error("accepted an unclosed quote")
	}
}

func TestParseSummary(t *testing.T) {
	summary, body := parseSummary("## Busy day\r\n\r\n- one\r\n")
	if summary != "Busy day" || body != "- one" {
		t.Errorf("%q %q", summary, body)
	}
}

func fmtPeriods(ps []period) string {
	var s []string
	for _, p := range ps {
		s = append(s, p.String())
	}
	return strings.Join(s, ",")
}
