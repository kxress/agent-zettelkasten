package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRel(t *testing.T, a archive, rel, content string) {
	t.Helper()
	write(t, filepath.Join(a.dir, filepath.FromSlash(rel)), content)
}

func paths(ts []target) string {
	var out []string
	for _, t := range ts {
		out = append(out, t.path)
	}
	return strings.Join(out, ",")
}

func TestResolve(t *testing.T) {
	a := indexArchive(t)
	writeRel(t, a, "desktop/topics/steam.md", "x\n")
	writeRel(t, a, "laptop/topics/steam.md", "x\n")
	writeRel(t, a, "desktop/topics/picom.md", "x\n")
	writeRel(t, a, "desktop/topics/shots/pic.png", "png")
	writeRel(t, a, "desktop/topics/guide/README.md", "x\n")
	ix := openTestIndex(t, a)
	from := "desktop/topics/picom.md"
	for _, c := range []struct{ target, want string }{
		{"picom", "desktop/topics/picom.md"},
		{"Picom.md", "desktop/topics/picom.md"},
		{"steam", "desktop/topics/steam.md,laptop/topics/steam.md"},
		{"desktop/topics/steam", "desktop/topics/steam.md"},
		{"/laptop/topics/steam", "laptop/topics/steam.md"},
		{"/topics/steam", ""},
		{"./steam", "desktop/topics/steam.md"},
		{"../../laptop/topics/steam", "laptop/topics/steam.md"},
		{"../../../x", ""},
		{"pic.png", "desktop/topics/shots/pic.png"},
		{"guide", "desktop/topics/guide/README.md"},
		{"nothing", ""},
	} {
		got, err := ix.resolve(from, c.target)
		if err != nil || paths(got) != c.want {
			t.Errorf("%s: %s, want %s (%v)", c.target, paths(got), c.want, err)
		}
	}
	if got, _ := ix.portableLink("desktop/topics/picom.md"); got != "picom" {
		t.Errorf("unique: %s", got)
	}
	if got, _ := ix.portableLink("laptop/topics/steam.md"); got != "laptop/topics/steam" {
		t.Errorf("ambiguous: %s", got)
	}
}

func TestLinkProblems(t *testing.T) {
	a := indexArchive(t)
	writeRel(t, a, "desktop/topics/a.md", "# Cause\n\n## Sub\n\nText ^b1\n")
	writeRel(t, a, "desktop/topics/dup.md", "x\n")
	writeRel(t, a, "laptop/topics/dup.md", "x\n")
	writeRel(t, a, "desktop/topics/from.md", "# Here\n\n[[a#Cause#Sub]] [[a#^b1]] [[#Here]] ok.\n\n[[none]] [[dup]] [[a#Missing]] [[a#^b2]] [[#Gone]]\n")
	ix := openTestIndex(t, a)
	got, err := ix.linkProblems("desktop/topics/from.md")
	want := []string{
		"[[none]] links to no file",
		"[[dup]] is ambiguous: desktop/topics/dup.md, laptop/topics/dup.md",
		`[[a#Missing]]: desktop/topics/a.md has no heading "Missing"`,
		"[[a#^b2]]: desktop/topics/a.md has no block ^b2",
		`[[#Gone]]: desktop/topics/from.md has no heading "Gone"`,
	}
	if err != nil || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%v\n%s", err, strings.Join(got, "\n"))
	}
}

func TestSetLinkTitles(t *testing.T) {
	for _, memory := range []bool{false, true} {
		a := indexArchive(t)
		if memory {
			os.RemoveAll(a.gitDir)
		}
		day := time.Date(2026, 12, 3, 15, 51, 0, 123e6, time.UTC)
		fm := desc("x")
		fm.title = "picom blur [hides] Steam's `menus` | popups"
		target, _ := a.scope(inbox).create(day, fm, "# Cause\n\nText ^b1\n")
		untitled := frontMatter{description: "u", tags: []string{"idea"}}
		writeRel(t, a, "inbox/zettels/2026/12/03/20261203T160000000Z.md", mustRender(t, untitled)+"\nBody\n")
		writeRel(t, a, "inbox/summaries/daily/2026/12/2026-12-03.md", "summary: S\n---\n\nx\n")
		body := "See [[20261203T155100123Z]], [[20261203T155100123Z|this fix]] and [[20261203T155100123Z#Cause#Sub]].\n" +
			"Block [[20261203T155100123Z#^b1]], embed ![[20261203T155100123Z]], local [[#Here]], summary [[2026-12-03]],\n" +
			"missing [[20991203T155100123Z]], untitled [[20261203T160000000Z]], code `[[20261203T155100123Z]]`.\n\n" +
			"| a |\n|---|\n| [[20261203T155100123Z]] |\n"
		writeRel(t, a, "desktop/topics/t.md", "---\ntags: [free]\n---\n"+body)
		ix := openTestIndex(t, a)
		if ix.memory != memory {
			t.Fatalf("memory = %v", ix.memory)
		}
		changed, err := ix.setLinkTitles(time.Now())
		if err != nil || strings.Join(changed, ",") != "desktop/topics/t.md" {
			t.Fatalf("changed %v, %v", changed, err)
		}
		title := "picom blur hides Steam's menus  popups"
		want := "---\ntags: [free]\n---\n" +
			"See [[20261203T155100123Z|" + title + "]], [[20261203T155100123Z|" + title + "]] and [[20261203T155100123Z#Cause#Sub|" + title + " > Cause > Sub]].\n" +
			"Block [[20261203T155100123Z#^b1|" + title + "]], embed ![[20261203T155100123Z]], local [[#Here]], summary [[2026-12-03]],\n" +
			"missing [[20991203T155100123Z]], untitled [[20261203T160000000Z]], code `[[20261203T155100123Z]]`.\n\n" +
			"| a |\n|---|\n| [[20261203T155100123Z\\|" + title + "]] |\n"
		if got := read(t, a, "desktop/topics/t.md"); got != want {
			t.Errorf("memory %v:\n%s", memory, got)
		}
		if changed, err := ix.setLinkTitles(time.Now()); err != nil || len(changed) != 0 {
			t.Errorf("second run changed %v, %v", changed, err)
		}

		// A title edited by hand reaches the linking note.
		data, _ := os.ReadFile(target)
		os.WriteFile(target, []byte(strings.Replace(string(data), "picom blur [hides] Steam's `menus` | popups", "Blur hides menus", 1)), 0o644)
		ix.refresh(time.Now())
		ix.setLinkTitles(time.Now())
		if got := read(t, a, "desktop/topics/t.md"); strings.Count(got, "|Blur hides menus]]") != 4 || !strings.Contains(got, "\\|Blur hides menus]]") {
			t.Errorf("after the title edit:\n%s", got)
		}
	}
}

func mustRender(t *testing.T, fm frontMatter) string {
	t.Helper()
	out, err := fm.render()
	if err != nil {
		t.Fatal(err)
	}
	return out
}
