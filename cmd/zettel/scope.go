package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

// inbox is the scope of notes that belong to no project.
const inbox = "inbox"

const inboxTopicAdvice = "a topic in the inbox; consider moving it to a project"

// reserved names cannot be projects: inbox is its own scope, and the others
// at the root are a v0.3 layout.
var reserved = []string{inbox, "zettels", "summaries", "topics"}

var projectName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// scope is the inbox or a project: a top-level folder of the archive with
// its own zettels, summaries and topics.
type scope struct {
	archive archive
	name    string
	dir     string
}

func (a archive) scope(name string) scope {
	return scope{archive: a, name: name, dir: filepath.Join(a.dir, name)}
}

// validProject reports why a name cannot be a project, or nil.
func validProject(name string) error {
	if slices.Contains(reserved, name) {
		return fmt.Errorf("%q is reserved", name)
	}
	if !projectName.MatchString(name) {
		return fmt.Errorf("project names use lower-case letters, digits, '.', '_' and '-' and start with a letter or digit, not %q", name)
	}
	return nil
}

// scopes lists the inbox and every project, sorted by name with the inbox
// first. Top-level folders that cannot be scopes are reported as problems.
func (a archive) scopes() ([]scope, []string, error) {
	entries, err := os.ReadDir(a.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}
	out := []scope{a.scope(inbox)}
	var problems []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == inbox || name[0] == '.' {
			continue
		}
		switch err := validProject(name); {
		case slices.Contains(reserved, name):
			problems = append(problems, name+"/: a v0.3 layout at the root; notes belong in inbox/ or a project folder")
		case err != nil:
			problems = append(problems, name+"/: not a project: "+err.Error())
		default:
			out = append(out, a.scope(name))
		}
	}
	return out, problems, nil
}

// due lists the stale summaries of every scope.
func (a archive) due(now time.Time) ([]period, error) {
	scopes, _, err := a.scopes()
	if err != nil {
		return nil, err
	}
	var out []period
	for _, s := range scopes {
		d, err := s.due(now)
		if err != nil {
			return nil, err
		}
		out = append(out, d...)
	}
	return out, nil
}

// summarize rebuilds the stale summaries of every scope.
func (a archive) summarize(now time.Time, run func(prompt string) (string, error), progress func(string)) (int, error) {
	scopes, _, err := a.scopes()
	if err != nil {
		return 0, err
	}
	ix, err := a.openIndex()
	if err != nil {
		return 0, err
	}
	defer ix.Close()
	written := 0
	var errs []error
	for _, s := range scopes {
		n, err := s.summarize(now, ix, run, func(p string) { progress(s.name + " " + p) })
		written += n
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", s.name, err))
		}
	}
	return written, errors.Join(errs...)
}
