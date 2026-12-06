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
	first, err := a.scope(inbox).create(now, desc("First"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.scope(inbox).create(now, desc("Second"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(a.dir, "inbox", "zettels", "2026", "12", "04", "20261204T010000999Z.md"); first != want {
		t.Errorf("first = %s, want %s", first, want)
	}
	if filepath.Base(second) != "20261204T010001000Z.md" {
		t.Errorf("second = %s", second)
	}
	data, _ := os.ReadFile(first)
	if string(data) != "---\ntitle: First\ndescription: First\ntags: [progress]\n---\n\nBody\n" {
		t.Errorf("content = %q", data)
	}
	if problems, _, err := a.check(); err != nil || len(problems) != 0 {
		t.Errorf("check = %v, %v", problems, err)
	}
}

func TestCreateRejectsBadSummary(t *testing.T) {
	a := userArchive(t.TempDir())
	for _, summary := range []string{"", " ", "a\nb"} {
		if _, err := a.scope(inbox).create(time.Now(), desc(summary), "Body"); err == nil {
			t.Errorf("summary %q accepted", summary)
		}
	}
}

func TestCheckFindsProblems(t *testing.T) {
	a := userArchive(t.TempDir())
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/12/03/20261203T120000000Z.md"), "no summary\n")
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/12/03/20261204T120000000Z.md"), "summary: x\n---\n")
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/12/03/20261203T130000000Z.md"), "summary: x\nsummary: y\n---\n")
	problems, _, err := a.check()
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
