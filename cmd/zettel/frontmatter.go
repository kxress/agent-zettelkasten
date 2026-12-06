package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// Strict front matter keys, in the order they are written.
var strictKeys = []string{"title", "description", "tags", "repo"}

// keptKeys are user keys that are copied as written and never reported;
// zettel.toml `keys` adds to them.
var keptKeys = []string{"metadata", "aliases", "cssclasses"}

// block is a top-level front matter entry: its key line with the indented,
// blank and comment lines after it, exactly as written. Lines before the
// first key have an empty key.
type block struct {
	key  string
	text string
}

// frontMatter is a note's header. The strict keys are parsed; every other
// block is kept as text and written back unchanged.
type frontMatter struct {
	title, description, repo string
	tags                     []string
	// has records which strict keys were present.
	has map[string]bool
	// blocks holds the user-built entries in file order.
	blocks []block
	// old is set for the v0.3 header: a `summary:` line and `---`.
	old bool
}

// fmIssue is something about a note's front matter that tidy cannot fix.
// Warnings are printed by sync; reports are listed by check.
type fmIssue struct {
	key     string
	message string
}

var keyLine = regexp.MustCompile(`^([^\s#:\-][^:]*?)\s*:(\s|$)`)

// splitNote separates the front matter, or the v0.3 header, from the body.
// ok is false when the note has neither.
func splitNote(text string) (fm frontMatter, body string, issues []fmIssue, ok bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if rest, found := strings.CutPrefix(text, "---\n"); found {
		var header string
		if header, body, found = cutFence(rest); found {
			fm, issues = parseFrontMatter(header)
			return fm, body, issues, true
		}
		return frontMatter{}, text, nil, false
	}
	first, rest, _ := strings.Cut(text, "\n")
	if summary, found := strings.CutPrefix(first, "summary:"); found {
		if second, body, _ := strings.Cut(rest, "\n"); second == "---" {
			fm = frontMatter{description: strings.TrimSpace(summary), has: map[string]bool{"description": true}, old: true}
			return fm, strings.TrimLeft(body, "\n"), nil, true
		}
	}
	return frontMatter{}, text, nil, false
}

// cutFence splits at the closing `---` line.
func cutFence(rest string) (header, body string, ok bool) {
	if strings.HasPrefix(rest, "---\n") || rest == "---" {
		return "", strings.TrimPrefix(strings.TrimPrefix(rest, "---"), "\n"), true
	}
	if i := strings.Index(rest, "\n---\n"); i >= 0 {
		return rest[:i+1], rest[i+5:], true
	}
	if h, found := strings.CutSuffix(rest, "\n---"); found {
		return h + "\n", "", true
	}
	return "", "", false
}

// splitBlocks cuts a header into top-level blocks.
func splitBlocks(header string) []block {
	var out []block
	for _, line := range strings.SplitAfter(header, "\n") {
		if line == "" {
			continue
		}
		if m := keyLine.FindStringSubmatch(line); m != nil {
			out = append(out, block{key: strings.Trim(m[1], `"'`), text: line})
			continue
		}
		if len(out) == 0 {
			out = append(out, block{})
		}
		out[len(out)-1].text += line
	}
	return out
}

func parseFrontMatter(header string) (frontMatter, []fmIssue) {
	fm := frontMatter{has: map[string]bool{}}
	var issues []fmIssue
	seen := map[string]bool{}
	for _, b := range splitBlocks(header) {
		if b.key == "" || !slices.Contains(strictKeys, b.key) {
			if b.key != "" && seen[b.key] {
				issues = append(issues, fmIssue{b.key, fmt.Sprintf("`%s` is written more than once", b.key)})
			}
			seen[b.key] = true
			fm.blocks = append(fm.blocks, b)
			continue
		}
		if fm.has[b.key] {
			issues = append(issues, fmIssue{b.key, fmt.Sprintf("`%s` was written twice; kept %s", b.key, map[bool]string{true: "both lists", false: "the last value"}[b.key == "tags"])})
		}
		fm.has[b.key] = true
		node, err := decodeBlock(b)
		switch b.key {
		case "tags":
			if err != nil {
				issues = append(issues, fmIssue{"tags", "`tags` is not valid YAML: " + err.Error()})
				continue
			}
			if !plainTags(node) {
				issues = append(issues, fmIssue{"tags", "`tags` must be a list of names"})
			}
			fm.tags = append(fm.tags, tagValues(node)...)
		default:
			value := plainValue(b)
			if err == nil && node.Kind == yaml.ScalarNode {
				value = node.Value
			} else if err == nil && node.Tag != "!!null" {
				issues = append(issues, fmIssue{b.key, fmt.Sprintf("`%s` must be one line of text", b.key)})
			}
			switch b.key {
			case "title":
				fm.title = value
			case "description":
				fm.description = value
			case "repo":
				fm.repo = value
			}
		}
	}
	return fm, issues
}

// decodeBlock parses one block as a one-key YAML mapping and returns its value.
func decodeBlock(b block) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(b.text), &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode || len(doc.Content[0].Content) != 2 {
		return nil, fmt.Errorf("not a single key")
	}
	return doc.Content[0].Content[1], nil
}

// plainValue reads a key line as text, for a hand edit that is not valid
// YAML such as `title: Fix: use x`.
func plainValue(b block) string {
	_, value, _ := strings.Cut(strings.SplitN(b.text, "\n", 2)[0], ":")
	value = strings.TrimSpace(value)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	return value
}

// tagValues reads a list, a comma-separated string or a single value.
func tagValues(n *yaml.Node) []string {
	var out []string
	add := func(s string) {
		for _, part := range strings.Split(s, ",") {
			if part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "#")); part != "" {
				out = append(out, part)
			}
		}
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if item.Kind == yaml.ScalarNode {
				add(item.Value)
			}
		}
	case yaml.ScalarNode:
		if n.Tag != "!!null" {
			add(n.Value)
		}
	}
	return out
}

// plainTags reports whether tags is a name, a list of names or empty.
func plainTags(n *yaml.Node) bool {
	switch n.Kind {
	case yaml.ScalarNode:
		return true
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if item.Kind != yaml.ScalarNode {
				return false
			}
		}
		return true
	}
	return false
}

// isUnknown reports whether a top-level key is neither strict nor kept.
func isUnknown(key string, extra []string) bool {
	return key != "" && !slices.Contains(strictKeys, key) && !slices.Contains(keptKeys, key) && !slices.Contains(extra, key)
}

// unknownKeys lists the issues for keys the CLI does not know; the agent
// moves their values into metadata.
func (fm frontMatter) unknownKeys(extra []string) []fmIssue {
	var issues []fmIssue
	for _, b := range fm.blocks {
		if isUnknown(b.key, extra) {
			issues = append(issues, fmIssue{b.key, fmt.Sprintf("unknown key `%s`; move its value into `metadata`", b.key)})
		}
	}
	return issues
}

// render writes the front matter: the strict keys generated in their order,
// then metadata, then every other block as written.
func (fm frontMatter) render() (string, error) {
	var b strings.Builder
	b.WriteString("---\n")
	for _, key := range strictKeys {
		var value *yaml.Node
		switch key {
		case "title":
			value = scalar(fm.title)
		case "description":
			value = scalar(fm.description)
		case "repo":
			value = scalar(fm.repo)
		case "tags":
			if len(fm.tags) > 0 {
				value = &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
				for _, t := range orderTags(fm.tags) {
					value.Content = append(value.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: t})
				}
			}
		}
		if value == nil {
			continue
		}
		out, err := yaml.Marshal(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar(key), value}})
		if err != nil {
			return "", err
		}
		b.Write(out)
	}
	for _, first := range []bool{true, false} {
		for _, blk := range fm.blocks {
			if (blk.key == "metadata") == first {
				b.WriteString(blk.text)
				if !strings.HasSuffix(blk.text, "\n") {
					b.WriteByte('\n')
				}
			}
		}
	}
	b.WriteString("---\n")
	return b.String(), nil
}

// metadataIssues reports a `metadata` that is not a mapping, the only check
// on it without a lint rule.
func (fm frontMatter) metadataIssues() []fmIssue {
	var issues []fmIssue
	for _, b := range fm.blocks {
		if b.key != "metadata" {
			continue
		}
		node, err := decodeBlock(b)
		switch {
		case err != nil:
			issues = append(issues, fmIssue{"metadata", "`metadata` is not valid YAML: " + err.Error()})
		case node.Kind != yaml.MappingNode && node.Tag != "!!null":
			issues = append(issues, fmIssue{"metadata", "`metadata` must be a mapping of keys to values"})
		}
	}
	return issues
}

// metadataBlock builds a `metadata` block from `--meta <key>=<value>`
// flags. A `.` in the key nests, and the value is one line of YAML, so
// numbers, booleans, dates and `[a, b]` lists keep their types. A key given
// again replaces the earlier value.
func metadataBlock(pairs []string) (block, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	for _, pair := range pairs {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			return block{}, fmt.Errorf("--meta %q: use <key>=<value>", pair)
		}
		if strings.ContainsAny(value, "\r\n") {
			return block{}, fmt.Errorf("--meta %q: the value must be one line", key)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(value), &doc); err != nil {
			return block{}, fmt.Errorf("--meta %q: %w", key, err)
		}
		val := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: ""}
		if len(doc.Content) == 1 {
			val = doc.Content[0]
		}
		if val.Kind == yaml.MappingNode && val.Style&yaml.FlowStyle == 0 {
			// `Fix: use x` is text; only `{a: 1}` is a mapping on one line.
			val = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
		}
		parts := strings.Split(key, ".")
		node := root
		for i, part := range parts {
			if strings.TrimSpace(part) == "" {
				return block{}, fmt.Errorf("--meta %q: empty key", key)
			}
			child := mappingValue(node, part)
			if i == len(parts)-1 {
				if child != nil {
					*child = *val
				} else {
					node.Content = append(node.Content, scalar(part), val)
				}
				break
			}
			if child == nil {
				child = &yaml.Node{Kind: yaml.MappingNode}
				node.Content = append(node.Content, scalar(part), child)
			} else if child.Kind != yaml.MappingNode {
				return block{}, fmt.Errorf("--meta %q: %q already has a value", key, strings.Join(parts[:i+1], "."))
			}
			node = child
		}
	}
	if len(root.Content) == 0 {
		return block{}, nil
	}
	var out strings.Builder
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2) // as Obsidian writes nested properties
	err := enc.Encode(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("metadata"), root}})
	if err = errors.Join(err, enc.Close()); err != nil {
		return block{}, err
	}
	return block{key: "metadata", text: out.String()}, nil
}

func mappingValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func scalar(s string) *yaml.Node {
	if s == "" {
		return nil
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Value: s}
}

// Lengths over which a title or description draws a warning.
const (
	titleWarnLength       = 80
	descriptionWarnLength = 200
)

// textIssues returns the missing title or description of a zettel or
// summary as reports, and lengths over the limits as warnings.
func (fm frontMatter) textIssues(needTitle bool) (reports, warnings []fmIssue) {
	for _, f := range []struct {
		key, value string
		limit      int
		need       bool
	}{{"title", fm.title, titleWarnLength, needTitle}, {"description", fm.description, descriptionWarnLength, true}} {
		switch n := utf8.RuneCountInString(f.value); {
		case n == 0 && f.need:
			reports = append(reports, fmIssue{f.key, fmt.Sprintf("no `%s`", f.key)})
		case n > f.limit:
			warnings = append(warnings, fmIssue{f.key, fmt.Sprintf("the %s is %d characters, over %d", f.key, n, f.limit)})
		}
	}
	return reports, warnings
}
