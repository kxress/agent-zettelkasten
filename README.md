# Agent Zettelkasten

A Git-synced Markdown Zettelkasten that coding agents write and read. `zettel` is the CLI; `plugin/` is a Claude Code plugin whose skills tell agents when to use it. There are no hooks: the agent decides what to record.

Version 2. It replaces the v1 request journal that was here before; To move a v1 journal, run the `zettel-migrate` skill in that repository; agents never start it on their own.

## Set up

Download `zettel` for your system from the [releases](https://github.com/kxress/agent-zettelkasten/releases) and put it on your PATH. To build it instead:

```sh
mise install
mise run build      # writes dist/zettel
```

Create the archive. It is a separate repository and should be private:

```sh
zettel init                 # local only
zettel init <remote-url>    # clone, or start from an empty remote
```

It lives in `zettelkasten` inside your Documents folder, or at `ZETTEL_HOME`. On Windows that is the real Documents folder, even when it has been moved to OneDrive or another drive. On Linux it follows `XDG_DOCUMENTS_DIR`. To add a remote later, run `zettel init <remote-url>` again.

Install the Claude Code plugin:

```sh
claude plugin marketplace add kxress/agent-zettelkasten
claude plugin install zettelkasten@agent-zettelkasten
```

For Codex, unpack `zettel_<version>_codex_skills.zip` from the release into `~/.agents/skills/`, or copy `codex/.agents/skills/*` from a checkout.

## Archive

```text
zettels/<yyyy>/<mm>/<dd>/<timestamp>.md   notes, dated in UTC
summaries/daily/<yyyy>/<mm>/<date>.md     one per finished UTC day
summaries/monthly/<yyyy>/<yyyy-mm>.md
summaries/yearly/<yyyy>.md
topics/<name>.md                          written only by you
```

A note is a summary line, a separator and Markdown:

```markdown
summary: The login bug came from a narrow cookie path
---

Body with [[wikilinks]] and #tags.
```

`zettel list --from 2026-12-01 --to 2026-12-03` reads dates as local days. Run `zettel help` for the rest.

## Summaries

`zettel summarize` writes a summary for each finished UTC day from its notes, each finished month from its days and each finished year from its months. Every summary ends with its sources and their Git blob hashes:

```markdown
#### Zettels

- [[20261203T155100123Z]] `a1b2c3d4e5f6`
```

A summary is rebuilt only when that list no longer matches its sources, so the model runs only for what changed; `git cat-file -p a1b2c3d4e5f6` shows what was summarized. When summaries are due, `new`, `append` and `sync` say so, and the capture skill runs `zettel summarize`. `--dry-run` lists them.

The summarizer is `claude -p --safe-mode --tools "" --no-session-persistence --model haiku`, with the prompt on stdin. Set `ZETTEL_SUMMARIZER` to use another command. A failed or empty run changes nothing.

## Project archives

A repository can keep its own notes in `zettelkasten/` at its root:

```sh
zettel init --project
```

Inside that repository, every command uses the project archive, so notes travel with the code. Commits include only `zettelkasten/`: other staged work stays staged, the project's hooks run and nothing is pushed. While the project is mid-merge or mid-rebase, notes wait for a later `zettel sync`.

Each project write also copies the project's notes, including ones teammates pushed, to the same paths in your user archive and syncs it, so the user archive holds everything. Deleting a project note does not delete the copy. Without a user archive, nothing is copied.

Pass `--user` to any command to use the user archive from inside a project.

## Sync

In the user archive, `new`, `append` and `sync` commit everything, merge the remote and push. Conflicting notes keep both sides. A topic conflict stops the sync and waits for you.

`new` and `append` redact text that looks like a credential. Direct edits are not checked.

## Develop

Edit skills in `.rulesync/`, then run `mise run generate`, which writes `plugin/skills/` and `codex/`. `mise run check` runs everything. Keep the version in `cmd/zettel/main.go` and `plugin/.claude-plugin/plugin.json` the same. Pushing a tag `v<version>` builds the binaries and publishes a release.

If your mise config sets `enable_tools`, allow this repository's tools first:

```sh
export MISE_ENABLE_TOOLS='go,node,npm:rulesync,npm:@fission-ai/openspec'
```
