package main

import (
	"path/filepath"
	"strings"
)

// xdgDocuments reads XDG_DOCUMENTS_DIR from a user-dirs.dirs file. It returns
// "" when the setting is missing or disabled, which the spec marks by pointing
// it at the home directory.
func xdgDocuments(config, home string) string {
	for line := range strings.Lines(config) {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "XDG_DOCUMENTS_DIR=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)
		if rest, ok := strings.CutPrefix(value, "$HOME"); ok {
			value = home + rest
		}
		if !filepath.IsAbs(value) || filepath.Clean(value) == filepath.Clean(home) {
			return ""
		}
		return filepath.Clean(value)
	}
	return ""
}
