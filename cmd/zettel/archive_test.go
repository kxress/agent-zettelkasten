package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var brt = time.FixedZone("BRT", -3*3600)

func TestCreateUsesUTCAndAvoidsCollisions(t *testing.T) {
	a := userArchive(t.TempDir())
	now := time.Date(2026, 12, 3, 22, 0, 0, 999e6, brt)
	first, err := a.create(now, "First", "Body")
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.create(now, "Second", "Body")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(a.dir, "zettels", "2026", "12", "04", "20261204T010000999Z.md"); first != want {
		t.Errorf("first = %s, want %s", first, want)
	}
	if filepath.Base(second) != "20261204T010001000Z.md" {
		t.Errorf("second = %s", second)
	}
	data, _ := os.ReadFile(first)
	if string(data) != "summary: First\n---\n\nBody\n" {
		t.Errorf("content = %q", data)
	}
	if problems, err := a.check(); err != nil || len(problems) != 0 {
		t.Errorf("check = %v, %v", problems, err)
	}
}

func TestCreateRejectsBadSummary(t *testing.T) {
	a := userArchive(t.TempDir())
	for _, summary := range []string{"", " ", "a\nb"} {
		if _, err := a.create(time.Now(), summary, "Body"); err == nil {
			t.Errorf("summary %q accepted", summary)
		}
	}
}

func TestListUsesLocalDays(t *testing.T) {
	a := userArchive(t.TempDir())
	for _, at := range []time.Time{
		time.Date(2026, 12, 3, 2, 59, 0, 0, time.UTC), // December 2 locally
		time.Date(2026, 12, 3, 3, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 4, 2, 59, 0, 0, time.UTC),
		time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC), // December 4 locally
	} {
		if _, err := a.create(at, at.Format(time.RFC3339), "Body"); err != nil {
			t.Fatal(err)
		}
	}
	from, to, err := localRange("2026-12-03", "2026-12-03", time.Now().In(brt))
	if err != nil {
		t.Fatal(err)
	}
	notes, err := a.list(from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 || notes[0].id != "20261203T030000000Z" || notes[1].id != "20261204T025900000Z" {
		t.Errorf("notes = %v", notes)
	}
}

func TestLocalRangeDefaults(t *testing.T) {
	now := time.Date(2026, 12, 3, 22, 0, 0, 0, brt)
	for _, c := range []struct{ from, to, start, end string }{
		{"", "", "2026-12-03", "2026-12-04"},
		{"2026-12-01", "", "2026-12-01", "2026-12-04"},
		{"", "2026-12-01", "2026-12-01", "2026-12-02"},
	} {
		start, end, err := localRange(c.from, c.to, now)
		if err != nil || start.Format(time.DateOnly) != c.start || end.Format(time.DateOnly) != c.end {
			t.Errorf("%+v: %v %v %v", c, start, end, err)
		}
	}
	if _, _, err := localRange("2026-12-03", "2026-12-01", now); err == nil {
		t.Error("reversed range accepted")
	}
}

func TestAppendStopsOnceSummarized(t *testing.T) {
	a := userArchive(t.TempDir())
	path, err := a.create(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC), "S", "Body")
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSuffix(filepath.Base(path), ".md")
	if _, err := a.append(id, "More"); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if string(before) != "summary: S\n---\n\nBody\n\nMore\n" {
		t.Errorf("content = %q", before)
	}
	daily := filepath.Join(a.dir, "summaries", "daily", "2026", "12", "2026-12-03.md")
	write(t, daily, "Day\n\n#### Zettels\n\n- [["+id+"]] `abc`\n")
	if _, err := a.append(id, "Late"); err == nil {
		t.Error("append to a summarized note succeeded")
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("refused append changed the note")
	}
	if _, err := a.append("../../x", "x"); err == nil {
		t.Error("invalid ID accepted")
	}
}

func TestCheckFindsProblems(t *testing.T) {
	a := userArchive(t.TempDir())
	write(t, filepath.Join(a.dir, "zettels/2026/12/03/20261203T120000000Z.md"), "no summary\n")
	write(t, filepath.Join(a.dir, "zettels/2026/12/03/20261204T120000000Z.md"), "summary: x\n---\n")
	write(t, filepath.Join(a.dir, "zettels/2026/12/03/20261203T130000000Z.md"), "summary: x\nsummary: y\n---\n")
	problems, err := a.check()
	if err != nil || len(problems) != 3 {
		t.Errorf("problems = %v, %v", problems, err)
	}
}

func TestRedact(t *testing.T) {
	long := strings.Repeat("a1B2", 12)
	for _, secret := range []string{
		"gh" + "p_" + long, "sk" + "-ant-" + long, "Authorization: Bearer " + long,
		"https://me:hunter2@example.com/x", "AK" + "IA" + strings.Repeat("A", 16),
		"-----BEGIN RSA " + "PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----",
	} {
		if out, changed := redact("x " + secret + " y"); !changed || strings.Contains(out, long) || strings.Contains(out, "hunter2") {
			t.Errorf("not redacted: %q", out)
		}
	}
	for _, prose := range []string{"token: expired", "the bearer token was rejected", "http://localhost:8080/a@b", "see sk-learn", "password reset flow"} {
		if out, changed := redact(prose); changed {
			t.Errorf("%q became %q", prose, out)
		}
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
