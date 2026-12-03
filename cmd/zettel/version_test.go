package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestVersionMatchesPlugin(t *testing.T) {
	data, err := os.ReadFile("../../plugin/.claude-plugin/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct{ Version string }
	if err := json.Unmarshal(data, &manifest); err != nil || manifest.Version != version {
		t.Errorf("plugin version %q, CLI version %q, %v", manifest.Version, version, err)
	}
}
