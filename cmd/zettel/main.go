// Command zettel maintains a Git-synced Markdown Zettelkasten.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// version matches plugin/.claude-plugin/plugin.json.
const version = "0.3.1"

const usage = `usage: zettel <command>

  new --title <text> --description <text> --tag <tag>... [--file <f>] [--meta <key>=<value>]...
                                     create a note; the body comes from stdin or a file
  sync                               commit, merge and push
  summarize                          write the daily, monthly and yearly summaries that are due
  check                              report malformed notes and summaries
  --help, --version

The archive is ZETTEL_HOME, or zettelkasten in your Documents folder; it is
created on first use.

summarize runs ZETTEL_SUMMARIZER, or
` + defaultSummarizer + `,
with the prompt on stdin.

Front matter tags, one or more per note, from this fixed set:
`

func help() string { return usage + tagGuide() }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, help())
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "zettel:", err)
		os.Exit(1)
	}
}

func run(command string, args []string) error {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	var title, description, file string
	var meta, tags repeated
	switch command {
	case "help", "-h", "--help":
		fmt.Print(help())
		return nil
	case "--version":
		fmt.Println(version)
		return nil
	case "new":
		flags.StringVar(&title, "title", "", "a short statement of the note's point")
		flags.StringVar(&description, "description", "", "one line that summarizes the note")
		flags.StringVar(&description, "summary", "", "the v0.3 name of --description")
		flags.StringVar(&file, "file", "", "read the body from a UTF-8 file")
		flags.Var(&tags, "tag", "a tag from the set, repeatable")
		flags.Var(&meta, "meta", "set a metadata key: <key>=<value>, repeatable")
	case "sync", "check", "summarize":
	default:
		return fmt.Errorf("unknown command %q\n%s", command, help())
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if command == "summarize" {
		return summarize()
	}
	a, err := openUserArchive()
	if err != nil {
		return err
	}
	switch command {
	case "new":
		tagList, err := newTags(tags)
		if err != nil {
			return err
		}
		for i, pair := range meta {
			// Quote a redacted value, or `[REDACTED]` would read as a list.
			key, value, _ := strings.Cut(pair, "=")
			if out := clean(value); out != value {
				meta[i] = key + "='" + strings.ReplaceAll(out, "'", "''") + "'"
			}
		}
		metadata, err := metadataBlock(meta)
		if err != nil {
			return err
		}
		body, err := readBody(file)
		if err != nil {
			return err
		}
		fm := frontMatter{title: strings.TrimSpace(clean(title)), description: strings.TrimSpace(clean(description)), tags: tagList, repo: noteRepo(a)}
		if metadata.text != "" {
			fm.blocks = []block{metadata}
		}
		_, long := fm.textIssues(true)
		for _, w := range long {
			fmt.Fprintln(os.Stderr, "zettel: warning:", w.message)
		}
		path, err := a.scope(inbox).create(time.Now(), fm, clean(body))
		if err != nil {
			return err
		}
		fmt.Println(path)
		warn(a.sync())
		notice()
	case "sync":
		// Never blocks: local work is committed, and the reason is a warning.
		if err := a.sync(); err != nil {
			fmt.Fprintln(os.Stderr, "zettel: warning: not synced:", err)
		}
		notice()
	case "check":
		problems, notes, err := a.check()
		if err != nil {
			return err
		}
		for _, p := range problems {
			fmt.Println(p)
		}
		fmt.Printf("checked %d notes in %s\n", notes, a.dir)
		if len(problems) > 0 {
			return fmt.Errorf("%d problems", len(problems))
		}
	}
	return nil
}

// summarize pulls, rebuilds the summaries that are due and syncs them.
func summarize() error {
	u, err := openUserArchive()
	if err != nil {
		return err
	}
	if err := u.sync(); err != nil {
		fmt.Fprintln(os.Stderr, "zettel: warning: working from the local copy:", err)
	}
	run, err := summarizer()
	if err != nil {
		return err
	}
	n, err := u.summarize(time.Now(), run, func(p string) { fmt.Fprintln(os.Stderr, "zettel: writing the", p, "summary") })
	fmt.Printf("%d summaries written\n", n)
	if n > 0 {
		err = errors.Join(err, u.sync())
	}
	return err
}

// notice says when summaries are due. It never calls a model.
func notice() {
	u, err := openUserArchive()
	if err != nil {
		return
	}
	if due, err := u.due(time.Now()); err == nil && len(due) > 0 {
		fmt.Fprintf(os.Stderr, "zettel: %d summaries are due; run `zettel summarize`\n", len(due))
	}
}

func readBody(file string) (string, error) {
	var data []byte
	var err error
	if file != "" {
		data, err = os.ReadFile(file)
	} else {
		if info, statErr := os.Stdin.Stat(); statErr == nil && info.Mode()&os.ModeCharDevice != 0 {
			return "", errors.New("pass the body on stdin or with --file")
		}
		data, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", errors.New("the body is not valid UTF-8; write it to a UTF-8 file and use --file")
	}
	body := strings.ReplaceAll(strings.TrimPrefix(string(data), "\xEF\xBB\xBF"), "\r\n", "\n")
	if strings.TrimSpace(body) == "" {
		return "", errors.New("the body is empty")
	}
	return body, nil
}

func clean(text string) string {
	out, changed := redact(text)
	if changed {
		fmt.Fprintln(os.Stderr, "zettel: warning: redacted text that looks like a credential")
	}
	return out
}

// warn reports a failed sync without failing the command: the note is on disk.
func warn(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "zettel: warning: the note is saved but not synced:", err)
	}
}

// repeated collects a flag given more than once.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }
