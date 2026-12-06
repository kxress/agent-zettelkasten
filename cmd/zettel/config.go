package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// config is `zettel.toml` at the archive root, the optional linter for
// user-built content. Without it nothing user-built is linted.
type config struct {
	// Keys are extra top-level front matter keys to keep.
	Keys []string  `toml:"keys"`
	Lint lintRules `toml:"lint"`
}

// lintRules leave content free when nil or false.
type lintRules struct {
	// Tags are the allowed hashtags, besides the tag set, nested ones included.
	Tags *[]string `toml:"tags"`
	// Metadata are the allowed top-level `metadata` keys.
	Metadata *[]string `toml:"metadata"`
	// Links reports links with no target or several, and missing headings
	// and blocks.
	Links bool `toml:"links"`
}

const configFile = "zettel.toml"

// loadConfig reads zettel.toml. An invalid file is reported as problems and
// lints nothing.
func (a archive) loadConfig() (config, []string) {
	var cfg config
	meta, err := toml.DecodeFile(filepath.Join(a.dir, configFile), &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return config{}, nil
	}
	if err != nil {
		return config{}, []string{configFile + ": " + err.Error()}
	}
	var problems []string
	for _, key := range meta.Undecoded() {
		name := key.String()
		switch {
		case len(key) == 2 && key[0] == "lint" && slices.Contains(strictKeys, key[1]):
			problems = append(problems, fmt.Sprintf("%s: `%s` is a strict field the CLI checks, not a lint rule", configFile, key[1]))
		default:
			problems = append(problems, fmt.Sprintf("%s: unknown key `%s`", configFile, name))
		}
	}
	for _, k := range cfg.Keys {
		if slices.Contains(strictKeys, k) || slices.Contains(keptKeys, k) {
			problems = append(problems, fmt.Sprintf("%s: `keys` lists `%s`, which the CLI already knows", configFile, k))
		}
	}
	if len(problems) > 0 {
		return config{}, problems
	}
	return cfg, nil
}

// hashtagAllowed applies the `tags` rule: the tag set's names, the listed
// tags and the tags nested under them, without case.
func (r lintRules) hashtagAllowed(tag string) bool {
	if r.Tags == nil {
		return true
	}
	if _, ok := parseTag(tag); ok {
		return true
	}
	return slices.ContainsFunc(*r.Tags, func(rule string) bool { return hashtagUnder(tag, rule) })
}

// hashtagUnder reports whether tag is rule or nested under it, without
// case, as `find --tag` matches.
func hashtagUnder(tag, rule string) bool {
	tag, rule = strings.ToLower(tag), strings.ToLower(strings.TrimPrefix(rule, "#"))
	return tag == rule || strings.HasPrefix(tag, rule+"/")
}

// lint lists the findings of the rules in one indexed file.
func (ix *index) lint(r lintRules, rel string) ([]string, error) {
	var findings []string
	if r.Tags != nil {
		tags, err := ix.strings(`SELECT DISTINCT t.tag FROM tags t JOIN files f ON f.id = t.file
			WHERE f.path = ? AND t.source = 'hashtag' ORDER BY t.tag`, rel)
		if err != nil {
			return nil, err
		}
		for _, t := range tags {
			if !r.hashtagAllowed(t) {
				findings = append(findings, fmt.Sprintf("hashtag #%s is not in the %s `tags` rule", t, configFile))
			}
		}
	}
	if r.Metadata != nil {
		keys, err := ix.strings(`SELECT j.key FROM files f, json_each(f.metadata) j
			WHERE f.path = ? AND json_type(f.metadata) = 'object' ORDER BY j.key`, rel)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if !slices.Contains(*r.Metadata, k) {
				findings = append(findings, fmt.Sprintf("metadata key `%s` is not in the %s `metadata` rule", k, configFile))
			}
		}
	}
	if r.Links {
		p, err := ix.linkProblems(rel)
		if err != nil {
			return nil, err
		}
		findings = append(findings, p...)
	}
	return findings, nil
}

func (ix *index) strings(query string, args ...any) ([]string, error) {
	rows, err := ix.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
