package main

import (
	"path/filepath"
	"testing"
)

func TestXDGDocuments(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	for config, want := range map[string]string{
		"# c\nXDG_DOCUMENTS_DIR=\"$HOME/Documentos\"\n": filepath.Join(home, "Documentos"),
		"XDG_DOCUMENTS_DIR=\"" + other + "\"\n":         other,
		"XDG_DOCUMENTS_DIR=\"$HOME/\"\n":                "",
		"XDG_DESKTOP_DIR=\"$HOME/Desktop\"\n":           "",
	} {
		if got := xdgDocuments(config, home); got != want {
			t.Errorf("%q: got %q, want %q", config, got, want)
		}
	}
}

func TestDefaultArchiveIsInDocuments(t *testing.T) {
	t.Setenv("ZETTEL_HOME", "")
	docs, err := documentsDir()
	if err != nil || !filepath.IsAbs(docs) {
		t.Fatalf("documents = %q, %v", docs, err)
	}
	if dir, _ := archiveDir(); dir != filepath.Join(docs, "zettelkasten") {
		t.Errorf("archive = %q", dir)
	}
}
