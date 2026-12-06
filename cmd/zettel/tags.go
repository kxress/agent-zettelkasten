package main

import (
	"fmt"
	"slices"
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

// orderTags puts the set's values first in the set's order, each once, then
// the other values as written, each once.
func orderTags(values []string) []string {
	var have [tagCount]bool
	var other []string
	for _, v := range values {
		if t, ok := parseTag(v); ok {
			have[t] = true
		} else if !slices.Contains(other, v) {
			other = append(other, v)
		}
	}
	var out []string
	for t := range tagCount {
		if have[t] {
			out = append(out, t.String())
		}
	}
	return append(out, other...)
}

// zettelTagIssues reports a zettel without a tag of the set, and each value
// outside it. Hashtags never count.
func zettelTagIssues(fm frontMatter) []fmIssue {
	var issues []fmIssue
	found := false
	for _, v := range fm.tags {
		if _, ok := parseTag(v); ok {
			found = true
		} else {
			issues = append(issues, fmIssue{"tags", fmt.Sprintf("tag `%s` is not in the tag set; write a subject as #%s in the body", v, v)})
		}
	}
	if !found {
		issues = append([]fmIssue{{"tags", "no front matter tag from the set: " + strings.Join(tagNames[:], ", ")}}, issues...)
	}
	return issues
}

// newTags checks `new --tag` values; any error lists the set.
func newTags(values []string) ([]string, error) {
	var bad []string
	for _, v := range values {
		if _, ok := parseTag(strings.TrimSpace(v)); !ok {
			bad = append(bad, v)
		}
	}
	switch {
	case len(values) == 0:
		return nil, fmt.Errorf("pass at least one --tag from the set:\n%s", tagGuide())
	case len(bad) > 0:
		return nil, fmt.Errorf("--tag %s is not in the set; tags say what kind of note this is:\n%sWrite subjects in the body, such as #%s.", strings.Join(bad, ", "), tagGuide(), strings.ToLower(strings.TrimPrefix(bad[0], "#")))
	}
	for i := range values {
		t, _ := parseTag(strings.TrimSpace(values[i]))
		values[i] = t.String()
	}
	return orderTags(values), nil
}

// convertOld turns a v0.3 note's header into front matter: the summary is
// the description, and hashtags of the set, with #checkpoint as progress,
// become tags. The body is not changed.
func convertOld(fm frontMatter, body string) frontMatter {
	if !fm.old {
		return fm
	}
	for _, h := range parseBody([]byte(body)).tags {
		if strings.EqualFold(h, "checkpoint") {
			h = tagProgress.String()
		}
		if _, ok := parseTag(h); ok {
			fm.tags = append(fm.tags, h)
		}
	}
	fm.tags = orderTags(fm.tags)
	fm.old = false
	return fm
}
