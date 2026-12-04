//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

// documentsDir follows the XDG user-dirs setting where there is one, as on
// most Linux desktops, and falls back to ~/Documents.
func documentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	if data, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs")); err == nil {
		if dir := xdgDocuments(string(data), home); dir != "" {
			return dir, nil
		}
	}
	return filepath.Join(home, "Documents"), nil
}
