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
const version = "0.2.0"

const usage = `usage: zettel <command>

  init [remote]                      create the user archive, or clone it
  init --project                     create a project archive in this repository
  new --summary <text> [--file <f>]  create a note; the body comes from stdin or a file
      [--at <time>] [--no-sync]      use an RFC 3339 time or note ID; write without syncing
  append [--file <f>] <id>           add to a note that is not summarized yet
  list [--from <date>] [--to <date>] list notes by local date (default: today)
  path [id]                          print the archive directory, or a note's path
  sync                               commit, merge and push
  check                              report malformed notes
  version

The user archive is ZETTEL_HOME, or zettelkasten in your Documents folder.
Inside a repository with a zettelkasten folder made by init --project, commands
use that project archive instead: they commit only that folder, never push, and
copy its notes to the user archive. Pass --user to any command to skip it.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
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
	var summary, file, from, to, at string
	var user, project, noSync bool
	maxArgs := 0
	if command != "init" && command != "version" {
		flags.BoolVar(&user, "user", false, "use the user archive even inside a project")
	}
	switch command {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "new":
		flags.StringVar(&summary, "summary", "", "one-line standalone summary")
		flags.StringVar(&file, "file", "", "read the body from a UTF-8 file")
		flags.StringVar(&at, "at", "", "note time, RFC 3339 or a note ID (default: now)")
		flags.BoolVar(&noSync, "no-sync", false, "write the note without committing; run sync later")
	case "append":
		flags.StringVar(&file, "file", "", "read the text from a UTF-8 file")
		maxArgs = 1
	case "list":
		flags.StringVar(&from, "from", "", "first local date, YYYY-MM-DD")
		flags.StringVar(&to, "to", "", "last local date, YYYY-MM-DD")
	case "init":
		flags.BoolVar(&project, "project", false, "create a project archive in the current repository")
		maxArgs = 1
	case "path":
		maxArgs = 1
	case "sync", "check", "version":
	default:
		return fmt.Errorf("unknown command %q\n%s", command, usage)
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > maxArgs {
		return fmt.Errorf("unexpected argument %q", flags.Arg(maxArgs))
	}

	switch command {
	case "version":
		fmt.Println(version)
		return nil
	case "init":
		if project {
			if flags.NArg() > 0 {
				return errors.New("a project archive has no remote of its own; it travels with the project")
			}
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			a, err := initProject(wd)
			if err != nil {
				return err
			}
			fmt.Println(a.dir)
			return a.sync()
		}
		dir, err := archiveDir()
		if err != nil {
			return err
		}
		if err := initArchive(dir, flags.Arg(0)); err != nil {
			return err
		}
		fmt.Println(dir)
		return userArchive(dir).sync()
	}

	a, err := openArchive(user)
	if err != nil {
		return err
	}
	switch command {
	case "new":
		when, err := parseTime(at, time.Now())
		if err != nil {
			return err
		}
		body, err := readBody(file)
		if err != nil {
			return err
		}
		var avoid []archive
		if u, err := openUserArchive(); err == nil && a.project {
			avoid = append(avoid, u)
		}
		path, err := a.create(when, clean(summary), clean(body), avoid...)
		if err != nil {
			return err
		}
		fmt.Println(path)
		if !noSync {
			warn(a.sync())
		}
	case "append":
		if flags.NArg() != 1 {
			return errors.New("append needs a note ID")
		}
		body, err := readBody(file)
		if err != nil {
			return err
		}
		release, err := a.lock()
		if err != nil {
			return err
		}
		defer release()
		// Pull first: another machine may have summarized the note already.
		// A project archive is pulled by the project's own workflow.
		var pullErr error
		if !a.project {
			pullErr = a.syncLocked()
		}
		path, err := a.append(flags.Arg(0), clean(body))
		if err != nil {
			return err
		}
		fmt.Println(path)
		if pullErr != nil {
			warn(errors.Join(pullErr, a.commitUnlessMerging()))
			return nil
		}
		warn(a.syncLocked())
	case "list":
		start, end, err := localRange(from, to, time.Now())
		if err != nil {
			return err
		}
		notes, err := a.list(start, end)
		if err != nil {
			return err
		}
		for _, n := range notes {
			fmt.Printf("%s  %s  %s\n", n.id, n.time.Local().Format("2006-01-02 15:04"), n.summary)
		}
	case "path":
		if flags.NArg() == 0 {
			fmt.Println(a.dir)
			return nil
		}
		t, err := parseID(flags.Arg(0))
		if err != nil {
			return err
		}
		if _, err := os.Stat(a.notePath(t)); err != nil {
			return err
		}
		fmt.Println(a.notePath(t))
	case "sync":
		return a.sync()
	case "check":
		problems, err := a.check()
		if err != nil {
			return err
		}
		for _, p := range problems {
			fmt.Println(p)
		}
		if len(problems) > 0 {
			return fmt.Errorf("%d malformed notes", len(problems))
		}
	}
	return nil
}

// parseTime accepts an RFC 3339 time or a note ID; empty means now.
func parseTime(at string, now time.Time) (time.Time, error) {
	if at == "" {
		return now, nil
	}
	if t, err := parseID(at); err == nil {
		return t, nil
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return t, fmt.Errorf("--at must be an RFC 3339 time or a note ID, got %q", at)
	}
	return t, nil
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
