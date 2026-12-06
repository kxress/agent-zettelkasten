package main

import "testing"

func TestParseTag(t *testing.T) {
	for name, want := range map[string]tag{"decision": tagDecision, "Progress": tagProgress, "IDEA": tagIdea} {
		if got, ok := parseTag(name); !ok || got != want {
			t.Errorf("parseTag(%q) = %v, %v", name, got, ok)
		}
	}
	for _, name := range []string{"", "correction", "checkpoint", "#decision"} {
		if _, ok := parseTag(name); ok {
			t.Errorf("parseTag(%q) accepted", name)
		}
	}
}
