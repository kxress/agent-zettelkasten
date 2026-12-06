# Agent Zettelkasten

A Git-synced Markdown Zettelkasten that coding agents write and read. `zettel` is the CLI; `plugin/` is a Claude Code plugin whose skills tell agents when to use it, and `codex/` holds the same skills for Codex. There are no hooks: the agent decides what to record.

The archive is one Git repository of plain Markdown. Its top-level folders are projects. It opens as a vault in Obsidian, and Foam reads it too.

## Set up

Download `zettel` for your system from the [releases](https://github.com/kxress/agent-zettelkasten/releases) and put it on your PATH. To build it instead:

```sh
mise install
mise run build      # writes dist/zettel
```

The archive is `zettelkasten` in your Documents folder, or `ZETTEL_HOME`. On Windows that is the real Documents folder, even when it has been moved to OneDrive or another drive; on Linux it follows `XDG_DOCUMENTS_DIR`. The first command creates it. To sync it, add a private remote:

```sh
git -C ~/Documents/zettelkasten remote add origin <url>
zettel sync
```

On another machine, clone that remote to the same place instead:

```sh
git clone <url> ~/Documents/zettelkasten
```

Install the Claude Code plugin:

```sh
claude plugin marketplace add kxress/agent-zettelkasten
claude plugin install zettelkasten@agent-zettelkasten
```

For Codex, unpack `zettel_<version>_codex_skills.zip` from the release into `~/.agents/skills/`, or copy `codex/.agents/skills/*` from a checkout.

The skills are `zettel-write`, which records notes, and `zettel-search`, which finds them. To move notes from older vaults, see [docs/migrating-vaults.md](docs/migrating-vaults.md).

## Who owns what

The archive has two kinds of content.

- **Yours:** the Markdown of every note, topic and summary, with its hashtags and wikilinks, and everything in `metadata`. The CLI reads it for search, never suggests names for it, and never changes it, except to redact credentials and to set the text of links to notes. It judges it only by lint rules you write in `zettel.toml`.
- **The CLI's:** folders, file names and IDs, the front matter keys `title`, `description`, `tags` and `repo`, the child lists in summaries, the text of links to notes, project config and Git. `sync` fixes these where it can, and `check` reports the rest. None of it is configurable.

Topics are yours alone: agents link to them but never write them.

## Layout

```text
<archive>/
  zettel.toml                 optional: extra front matter keys and lint rules
  inbox/                      notes that belong to no project yet
  <project>/
    project.toml              repos = [...], synced
    project.local.toml        paths = [...], this machine only
    zettels/yyyy/mm/dd/<id>.md
    summaries/daily/yyyy/mm/yyyy-mm-dd.md
    summaries/monthly/yyyy/yyyy-mm.md
    summaries/yearly/yyyy.md
    topics/<name>.md          written only by you
```

The inbox and every project have the same layout. Project names match `[a-z0-9][a-z0-9._-]*`; renaming a project is moving its folder.

## Notes

```markdown
---
title: picom blur hides Steam's popup menus
description: Steam's menus are override-redirect windows that picom blurred away; excluding them by class_g fixed it
tags: [discovery, problem]
repo: github.com/kxress/steam-twill@steam-theme
metadata:
  ticket: 42
---

Body with [[20261203T155100123Z]], [[reporting]] and #steam.
```

- **ID:** the file name, a UTC time to the millisecond. The folder is its UTC date.
- **`title`:** a short statement of the note's point, never only its topic, such as `Keep master as the default branch in kxress repos` rather than `Branch naming`. One line; a warning over 80 characters.
- **`description`:** a one-line summary with the cause, outcome or context the title leaves out. A warning over 200 characters.
- **`tags`:** one or more from a fixed set, saying what kind of statement the note makes:

  | Tag | Meaning |
  |---|---|
  | `decision` | a choice and its reason |
  | `discovery` | a cause or behaviour found |
  | `problem` | something broken or blocking |
  | `question` | open, unanswered |
  | `idea` | proposed, not decided |
  | `reference` | facts to look up again: commands, setups |
  | `progress` | where work stands: what is done, what is next |

- **`repo`:** the repository and branch the note is about, written by `new`. It lets filing move inbox notes and `find --repo` search across projects.
- **`metadata`:** any mapping you like, set with `new --meta key=value` (`.` nests, values are YAML) or by hand, and searched with `find --meta`. The CLI never changes it.
- **Other keys:** Obsidian's `aliases` and `cssclasses`, and the keys in `keys` in `zettel.toml`, are kept as written. Any other key draws a warning; move it into `metadata`.
- **Hashtags** in the body are subjects to search by. **Wikilinks** point at one note, by bare ID, or at a topic by name; use the full path from the archive root when a name repeats.

Summaries have the same front matter without `tags` and `repo`. Topics' front matter is free.

### Link titles

`sync` sets the text of every link to a note to that note's title, so `[[20261203T155100123Z]]` becomes `[[20261203T155100123Z|picom blur hides Steam's popup menus]]`, which both editors show as the title. When a title changes, every link to it follows. Links to topics, summaries and other files, embeds and links within a note keep their text.

### Lint

`zettel.toml` is optional:

```toml
keys = ["publish"]          # extra front matter keys to keep

[lint]
tags = ["steam", "ssh"]     # allowed hashtags, besides the tag set; nested ones too
metadata = ["ticket"]       # allowed metadata keys
links = true                # report broken and ambiguous links
```

Without a rule, that content is free. `new` and `sync` warn about findings, `check` reports them, and `where` prints the rules so agents follow them.

## Projects

A project says which repositories and folders it holds:

```toml
# project.toml
repos = ["github.com/kxress/steam-twill", "github.com/kxress/dotfiles@steam-*"]
```

```toml
# project.local.toml
paths = ['G:\repos\desktop']
```

A `repos` entry is a remote without scheme, user or `.git`, optionally with `@<branch>`; `*` matches anything but `/`. Every clone, worktree and branch of a repository with a remote resolves to its project on any machine, with no setup. `paths` are for folders and repositories without a remote, and stay on one machine.

A command picks its project in this order:

1. `--project <name>`;
2. inside the archive, the project folder you are in;
3. in a repository, an entry with a matching branch, then an exact entry, then a pattern;
4. a local path holding the repository or folder, deepest first;
5. the inbox.

Two projects matching at one step is a warning, and the note goes to the inbox. When a repository is in no project, `new` and `where` suggest where it likely belongs.

`zettel file <project> [<repo> | @<branch> | <path>]` adds the current repository or folder, or the one given, to a project, creating it if new, and removes it from any other. It then moves inbox notes whose `repo` the project now claims. `zettel file inbox` keeps a repository in the inbox on purpose and stops the suggestions. Removing an entry is a hand edit.

## Commands

```text
zettel new --title <t> --description <d> --tag <tag>... [--meta k=v]... [--file f] [--project p]
zettel find [<query>...] [--date d] [--tag t]... [--meta k[=v]]... [--links-to x] [--repo r] [--project p | --all]
zettel where
zettel file <project> [<repo> | @<branch> | <path>]
zettel sync
zettel summarize
zettel check
```

- `new` takes the body from stdin or `--file`, prints the note's path, and says which project it went to and why.
- `find` lists notes newest first, or ranked when given a query. Quoted phrases must appear exactly; the `query:` line shows how the query was read. `find <id>` lists notes like that one. Dates are local days, months or years, with `..` for ranges.
- `where` prints the current project, its latest summary and notes, the tag set, the hashtags and metadata keys in use, and the lint rules.
- `check` reports problems anywhere in the archive and exits nonzero.

`--help` after any command prints the usage.

## Search

Search uses an index in `.git/zettel/index.db`. It is disposable: never committed, rebuilt when missing or from another version, and brought up to date by every command. A query combines BM25 full-text search with a small embedding model built into the binary, so it matches meaning as well as words.

## Summaries

`zettel summarize` writes a summary for each finished UTC day of a project from its notes, each month from its days and each year from its months. Every summary ends with its sources and their Git blob hashes:

```markdown
#### Zettels

- [[20261203T155100123Z|picom blur hides Steam's popup menus]] `a1b2c3d4e5f6`
```

A summary is rewritten only when that list no longer matches its sources, so the model runs only for what changed; `git cat-file -p a1b2c3d4e5f6` shows what was summarized. Summaries of days and months are linked by their full path, since days repeat across projects. A rewrite keeps the summary's `metadata`.

The summarizer is `claude -p --safe-mode --tools "" --no-session-persistence --model haiku`, run in an empty folder with the prompt on stdin. Set `ZETTEL_SUMMARIZER` to use another command that reads a prompt on stdin, such as `codex exec`. A reply without a title, description or body is not saved; it stays due, with a warning, for the next run. `new` and `sync` never call a model: they say when summaries are due, and the skill runs `zettel summarize`.

## Sync

Every write commits, fetches, merges and pushes; reads fetch at most once a minute. Before committing, `sync` tidies changed notes: it puts the front matter keys in order, converts line endings, redacts credentials and converts notes in the old `summary:` form. It also files inbox notes and sets link titles. The same pass runs over what a merge brings in, before the push.

Merges never stop for notes: zettels, topics and `project.toml` merge by union, and a summary conflict takes the other machine's side, since it is rewritten anyway. Without a remote, sync only commits. A sync that fails is a warning; local work stays committed.

## Develop

Edit skills in `.rulesync/`, then run `mise run generate`, which writes `plugin/skills/` and `codex/`. `mise run check` runs everything. Keep the version in `cmd/zettel/main.go` and `plugin/.claude-plugin/plugin.json` the same. Pushing a tag `v<version>` builds the binaries and publishes a release.

If your mise config sets `enable_tools`, allow this repository's tools first:

```sh
export MISE_ENABLE_TOOLS='go,node,npm:rulesync,npm:@fission-ai/openspec'
```
