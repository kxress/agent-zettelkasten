package main

import (
	"fmt"
	"strings"
)

// tag is a value of the fixed tag set that front matter `tags` holds.
// Subjects go in the body as hashtags; this set cannot be extended.
type tag int

const (
	tagDecision tag = iota
	tagDiscovery
	tagProblem
	tagQuestion
	tagIdea
	tagReference
	tagProgress
	tagCount
)

var tagNames = [tagCount]string{"decision", "discovery", "problem", "question", "idea", "reference", "progress"}

var tagMeanings = [tagCount]string{
	"a choice and its reason",
	"a cause or behaviour found",
	"something broken or blocking",
	"open, unanswered",
	"proposed, not decided",
	"facts to look up again: commands, setups",
	"where work stands: what is done, what is next",
}

func (t tag) String() string { return tagNames[t] }

// parseTag matches a name of the set without case.
func parseTag(name string) (tag, bool) {
	for t := range tagCount {
		if strings.EqualFold(name, tagNames[t]) {
			return t, true
		}
	}
	return 0, false
}

// tagGuide lists the set with its meanings, one per line.
func tagGuide() string {
	var b strings.Builder
	for t := range tagCount {
		fmt.Fprintf(&b, "  %-10s %s\n", t, tagMeanings[t])
	}
	b.WriteString("A fixed bug is problem and discovery; finished work with nothing learned is progress.\nSubjects go in the body as #hashtags.\n")
	return b.String()
}
