// Command zettel maintains a Git-synced Markdown Zettelkasten.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// version matches plugin/.claude-plugin/plugin.json.
const version = "0.3.1"

const usage = `usage: zettel <command>

  new --title <text> --description <text> --tag <tag>... [--meta <key>=<value>]... [--file <f>] [--project <p>]
        create a note in the project this folder resolves to; the body comes from stdin or a file
  find [<query>...] [--date <d>] [--tag <t>]... [--meta <k>[=<v>]]... [--links-to <x>] [--repo <r>] [--project <p> | --all]
        list notes, newest first, or ranked by a query; "quoted phrases" must appear
  where
        show this folder's project, its latest notes, the tags, hashtags and metadata keys in use
  file <project> [<repo> | @<branch> | <path>]
        map this repository or folder, or the one given, to a project, creating it if new
  sync
        tidy, commit, merge and push
  summarize
        write the daily, monthly and yearly summaries that are due
  check
        report problems anywhere in the archive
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
	switch command {
	case "help", "-h", "--help":
		fmt.Print(help())
		return nil
	case "--version":
		fmt.Println(version)
		return nil
	case "new", "find", "where", "file", "sync", "check", "summarize":
	default:
		return fmt.Errorf("unknown command %q\n%s", command, help())
	}
	if slices.ContainsFunc(args, func(a string) bool { return a == "-h" || a == "-help" || a == "--help" }) {
		fmt.Print(help())
		return nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	a, err := openUserArchive()
	if err != nil {
		return err
	}
	switch command {
	case "new":
		return newNote(a, dir, args)
	case "find":
		return find(a, dir, args)
	case "where":
		return whereCmd(a, dir, args)
	case "file":
		return fileCmd(a, dir, args)
	}
	if len(args) > 0 {
		return fmt.Errorf("unexpected argument %q", args[0])
	}
	switch command {
	case "summarize":
		return summarize(a)
	case "sync":
		// Never blocks: local work is committed, and the reason is a warning.
		if err := a.sync(); err != nil {
			warnf("not synced: %v", err)
		}
		notice(a)
	case "check":
		problems, notes, err := a.check()
		if err != nil {
			return err
		}
		for _, p := range problems {
			fmt.Fprintln(stdout, p)
		}
		fmt.Fprintf(stdout, "checked %d notes in %s\n", notes, a.dir)
		if len(problems) > 0 {
			return fmt.Errorf("%d problems", len(problems))
		}
	}
	return nil
}

// summarize pulls, rebuilds the summaries that are due and syncs them.
func summarize(u archive) error {
	if err := u.sync(); err != nil {
		warnf("working from the local copy: %v", err)
	}
	run, err := summarizer()
	if err != nil {
		return err
	}
	n, err := u.summarize(time.Now(), run, func(p string) { fmt.Fprintln(stderr, "zettel: writing the", p, "summary") })
	fmt.Fprintf(stdout, "%d summaries written\n", n)
	if err != nil {
		// What failed stays due, and the next run tries again.
		for _, line := range strings.Split(err.Error(), "\n") {
			warnf("not written: %s", line)
		}
	}
	if n > 0 {
		if err := u.sync(); err != nil {
			warnf("not synced: %v", err)
		}
	}
	return nil
}

// notice says when summaries are due. It never calls a model.
func notice(u archive) {
	if due, err := u.due(time.Now()); err == nil && len(due) > 0 {
		fmt.Fprintf(stderr, "zettel: %d summaries are due; run `zettel summarize`\n", len(due))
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
