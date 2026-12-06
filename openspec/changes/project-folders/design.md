## Context

v0.3.1 has a user archive plus optional project archives inside repositories, a CLI of twelve commands, and a summarizer that runs `claude -p`. The user is the only user, works on several machines, uses worktrees a lot, and has projects that span several repositories. The goal is one archive whose folders are projects, and a smaller CLI that does more implicitly and tells agents what to do next.

## Goals / Non-Goals

**Goals:**
- One archive and one repository; every top-level folder is a project or the inbox.
- A directory resolves to the same project from any clone, worktree or branch, on any machine, with no per-machine setup for repositories that have a remote.
- One project can hold many repositories, including ones that do not exist yet.
- Notes hold no machine-specific data.
- The archive opens in Obsidian and in Foam with the same links and tags the CLI sees.
- Markdown and `metadata` are entirely user-built; everything else is strict, opinionated and not configurable.
- Queries stay fast on a large archive, while the Markdown files stay the only source of truth.
- The CLI does only what agents get wrong, never refuses to save a note because of the archive's state, and prints the next step when one is needed.

**Non-Goals:**
- Sharing notes with others through project repositories.
- Summaries across projects.
- Creating projects for unknown repositories without being asked.
- A migration command. The user's vaults are migrated from a written plan.
- Search syntax beyond quoted phrases, and result limits. Filters are flags.
- A model service, download or GPU. The only model the CLI runs is a small static embedding model built into its binary, used only for search.
- Data that exists anywhere but in the Markdown files and cannot be rebuilt from them.

## Decisions

### Ownership

The archive has two kinds of content.

**User-built:** the Markdown of every note, topic and summary, including its hashtags and wikilinks, the names in `tags`, and everything in `metadata`. The CLI:
- reads them for search;
- never suggests names or values for them;
- never changes them, except to redact credentials;
- judges them only by lint rules the user writes in `zettel.toml`, and reports nothing about them without rules.

**Strict:** everything else, which the CLI defines, writes where it can, fixes on sync where it can, and reports in `check` otherwise. None of it is configurable:
- folders, file names and IDs;
- the front matter keys and the form of their values;
- `title`, `description`, `labels` and `reference`;
- the child lists in summaries;
- project config and Git.

### Layout

```
<ZETTEL_HOME, default ~/Documents/zettelkasten>/
  .gitattributes            * text=auto eol=lf
                            */zettels/** merge=union
                            */project.toml merge=union
  .gitignore                */project.local.toml
  .git/zettel/index.db      disposable local index
  zettel.toml               optional lint rules for user-built content
  inbox/
    zettels/yyyy/mm/dd/<id>.md
    summaries/daily/yyyy/mm/yyyy-mm-dd.md
    summaries/monthly/yyyy/yyyy-mm.md
    summaries/yearly/yyyy.md
  <project>/
    project.toml            repos = [...]
    project.local.toml      paths = [...]
    topics/<name>.md
    zettels/...
    summaries/...
```

A scope is the inbox or a project, and has a folder; note, summary, link and check code takes a scope. Every top-level folder not starting with `.` is a scope, and both config files are optional. Project names match `[a-z0-9][a-z0-9._-]*`. `inbox` is reserved, and so are `zettels`, `summaries` and `topics`, so that `check` catches a v0.3 layout at the root. Renaming a project is a move of its folder. There is one Git repository, one lock and one sync.

### Note format

```markdown
---
title: picom blur hides Steam's popup menus
description: Steam's menus are override-redirect windows that picom blurred away; excluding them by class_g fixed it
labels: [discovery, problem]
reference: github.com/kxress/steam-twill@steam-theme
tags: [steam]
metadata:
  priority: high
  ticket: 42
---

Body with [[20261203T155100123Z]], [[reporting]] and #steam.
```

The ID is the file name: UTC, millisecond precision, `yyyymmddThhmmssSSSZ`, and the folder is its UTC date. Front matter makes the archive readable as an Obsidian vault, whose link and tag syntax it already uses.

The front matter keys are a closed set, in this order:

| Key | Owner | On zettels |
|---|---|---|
| `title` | strict: one line, a short statement (see Title and description) | required |
| `description` | strict: one line, the note's summary | required |
| `labels` | strict: typed, one-line array (see Labels) | required, at least one |
| `reference` | strict: written by the CLI (see Reference) | when in a repository with a remote |
| `tags` | names user-built, form strict: one-line array | optional, adds to the inline tags |
| `metadata` | user-built mapping (see Metadata) | optional |

- There is no project key, because the folder says it, and no paths, because they differ per machine.
- No other top-level key is allowed. `sync` moves any other key into `metadata` with a warning, so nothing is lost. When `metadata` already has that name, `sync` leaves the key and `check` reports it.
- Editor keys such as Obsidian's `aliases` and `cssclasses` and Foam's `type` and `alias` are moved the same way. Aliases in particular would make the editors resolve links that the CLI does not.

`sync` rewrites notes in the v0.3 form (`summary:` line, `---`) into front matter, with the old summary as `description`, and moves their hashtags from the label vocabulary into `labels`. This one-time conversion is the only time the CLI changes a body for anything other than redaction. A converted note has no `title`, so `sync` warns and `check` reports it until one is written. Summaries use the same front matter without `reference`.

**Title and description.** Both are in the note, so the note stays the source of truth about itself; summaries and listings are built from them.
- `title` names the note, in the style of Andy Matuschak's note titles: a short, specific statement of its point, such as the decision, finding, problem, question or state, never just a topic. File names are IDs, so this is the only readable name a note has. Foam shows it in its graph and link completion, and publishers such as Quartz and Hugo read it.
- `description` is the note's one-line summary: what happened, why, and the outcome or context, which the title leaves out. `find`, `where`, similar-note detection and the summaries' inputs use it.
- Both are required on zettels and summaries, set with `--title` and `--description`, and must be one line. `new`, `summarize --write` and `sync` warn, and still write, when a title is longer than 80 characters or a description longer than 200. `check` reports a missing one, not a long one.

| Label | Weak title | Good title |
|---|---|---|
| decision | Branch naming | Keep `master` as the default branch in kxress repos |
| discovery | picom notes | picom blur hides Steam's popup menus |
| problem | Steam icons | Steam Twill icons vanish after a Steam client update |
| question | Worktrees | Should a note record which worktree it came from? |
| checkpoint | Session notes | Steam Twill sidebar done; panel theming next |

**Reference.** One key for repository and branch, in the form of a `repos` entry without patterns, so notes and entries compare directly:
- the repository is the normalized remote that matched a project, else `origin`, else the first remote;
- `@` and the current branch follow, and are left out on a detached HEAD;
- `new` writes it when the current directory is in a repository with a remote, in every scope;
- it splits at the first `@`, because a normalized remote holds none and a branch may.

`reference` on every note lets `zettel file` and `sync` move inbox notes, lets `find --reference` search across projects and branches, and lets suggestions see where a repository's notes already are.

**Metadata.** `metadata` is a YAML mapping on any note type, and it is entirely user-built: any keys, any values, any nesting.
- **CLI behaviour:**
  - The CLI never suggests keys and never adds, removes or changes anything inside it. The exceptions are credential redaction and moving stray top-level keys in.
  - No later version will use it, so its keys cannot clash with the CLI's.
  - Tidy and `summarize --write` keep it as written, with its order and comments.
- **Setting it:** `new --meta <key>=<value>` sets a key. The flag repeats, `.` in the key nests (`--meta source.kind=interview`), and the value is parsed as one line of YAML, so numbers, booleans, dates and `[a, b]` lists keep their types. Editing the file and running `sync` works too.
- **Searching it:** `find --meta <key>` matches notes that have the key. `find --meta <key>=<value>` matches notes whose value, or one of whose list items, equals the given value.
- **Checks:** without a lint rule, the only check is that `metadata` is a mapping. A lint rule can restrict its keys.
- **Editors:** Obsidian's Properties view does not edit nested values; they stay in the file and are edited in source mode. Foam ignores the key.

### Obsidian and Foam compatibility

The archive must open as a vault in Obsidian and as a workspace in Foam, with the same links and tags in both and in the CLI.

**Parsing.** The CLI parses Markdown with goldmark, which follows CommonMark, and three `go.abhg.dev/goldmark` extensions:
- `wikilink` for links;
- `hashtag` with its Obsidian variant for tags;
- `frontmatter` for front matter.

As in both editors, text in fenced, indented and inline code and in HTML is never a link or tag. A `# Heading` is a heading, and `#` inside a URL or a link is not a tag. Front matter is edited as a YAML node tree, so `metadata` and comments stay as written. `title` and `description` are written as YAML strings, quoted when they start with `#` or hold `: `.

**Tags.** Tags follow Obsidian's syntax, which Foam also reads:
- `#` then letters in any script, digits, emoji, `_`, `-` and `/`;
- at least one non-digit, so `#1984` is not a tag and `#y1984` is;
- no spaces;
- `/` nests, so `#problem/ssh` is under `#problem`;
- compared without case.

Front matter `tags` is written like `labels`: a one-line YAML array of names without `#`, `tags: [steam, ssh]`, which Obsidian reads as a list. The CLI also reads Foam's `tags: a, b` and block lists, and tidy rewrites them into one line.

Tags are user-built: any tag can be written and searched, the CLI suggests none, and nothing is reported about them unless a lint rule restricts them. `find --tag steam` also finds `#steam/icons`.

**Labels.** Labels are not tags. They are the note's type, a strict field: the front matter key `labels`, a YAML array of values from a fixed set the CLI defines.
- **Format:** written on one line as a YAML flow array, in the set's order with each label once, `labels: [decision, problem]`, which Obsidian reads as a list property. `new --label problem --label decision` writes the same line. The CLI also reads:
  - a comma-separated string, `labels: decision, problem`, and a single label, `labels: decision`;
  - a block list, which Obsidian writes when a property is edited in its Properties view.

  Tidy rewrites both, and arrays out of order or with repeats, into the one-line array in the set's order. A mapping, or items that are not plain strings, is a `check` problem.
- **Typed:** the set, in its order, is `decision discovery problem question idea reference correction checkpoint`. In the code it is an enumeration, not free strings. The set is the same for every note type, and neither `zettel.toml` nor anything else can extend it.
- **Enforced:**
  - `new` requires at least one `--label` and rejects values outside the set, listing the set.
  - `sync` warns about a zettel without labels and about values outside the set.
  - `check` reports both.
- **Note types:** every zettel has labels. Topics and summaries may carry them, with values from the same set. `find --label` searches every note type.
- **Kept apart from tags:** a hashtag never becomes a label, and a label never becomes a tag. `#decision` in a body is a tag named `decision`, not a label. Obsidian shows `labels` as a list property and Foam ignores it, so labels never appear among either editor's tags.

**Links.** The CLI reads every form both editors write:
- `[[x]]`, `[[x|text]]`;
- `[[x#Heading]]`, `[[x#Heading#Sub]]`, `[[x#^block]]`, `[[#Heading]]`;
- `![[x]]` embeds of any of them.

A target resolves to:
1. a path from the archive root when it starts with `/`, or from the note when it starts with `./` or `../` (Foam path links);
2. otherwise the one file whose path from the archive root ends with `x` at a `/` boundary, ignoring case, with `.md` optional for Markdown. This covers a bare name, any longer suffix (Foam identifiers) and the full path (Obsidian's absolute path in vault);
3. otherwise a folder `x` holding `index.md` or `README.md` (Foam).

Links are user-built. `find --links-to` uses this resolution. Only the `links` lint rule makes `sync` warn about, and `check` report:
- a link with no target;
- a link with several targets, which each editor settles differently;
- a `#Heading` that the target lacks;
- a `#^block` with no `^block` marker in the target.

**Portable forms.** Links the CLI writes, which are the child lists in summaries, use only forms both editors resolve alike:
- a bare name when it is unique in the archive, which note IDs always are;
- otherwise the full path from the archive root, without a leading `/` or `.md`.

For example: `[[20261203T155100123Z]]`, `[[desktop/summaries/daily/2026/12/2026-12-03]]`. The skills explain these forms so that agents' links resolve in both editors, but tidy never rewrites a link in a body.

Foam's link reference definitions are off by default in Foam and are not generated; existing ones are left alone.

### Lint

`zettel.toml` at the archive root is the user's optional linter for user-built content. It is synced and merged like any file:

```toml
[lint]
tags = ["steam", "ssh", "git"]
metadata = ["priority", "ticket", "source"]
links = true
```

| Rule | Effect |
|---|---|
| `tags` | Only these tags are allowed, inline and in front matter. An allowed tag also allows the tags nested under it, and names compare without case. |
| `metadata` | Only these top-level `metadata` keys are allowed. |
| `links` | Report the link problems listed under Links. |

- A rule that is absent leaves that content free. Without the file, nothing user-built is linted.
- **Findings:**
  - `new` and `sync` warn about findings in the notes they write or that changed, and still save them.
  - `check` reports findings over the whole archive and exits nonzero.
  - `where` prints the rules, so agents see the allowed names before writing.
- Strict fields are not lint rules: a `title`, `description`, `labels` or `reference` rule, or any unknown key, makes the file invalid, and `check` reports it.

### Project config

`project.toml`, synced:

```toml
repos = [
  "github.com/kxress/dotfiles@steam-*",
  "github.com/kxress/steam-*",
]
```

`project.local.toml`, this machine only:

```toml
paths = ['G:\repos\desktop']
```

- A `repos` entry is a normalized remote, optionally followed by `@<branch>`. In both parts `*` matches any characters except `/`.
- `project.local.toml` may also list `repos`. Lists from both files are concatenated.
- `paths` in `project.toml` is ignored and reported by `check`.
- The CLI writes entries one per line, sorted and without duplicates, so the union merge of two machines' additions stays valid TOML. Loading ignores duplicates.
- Comments in a file the CLI rewrites are lost. Unknown keys are reported by `check`.

Parser: `github.com/BurntSushi/toml`, pure Go and stable.

### Remote normalization

Remotes become `host/path`:
- no scheme, user, port, trailing `/` or `.git`;
- the scp form `host:path` becomes `host/path`;
- the host is lowercased, and the path keeps its case;
- an `@` left in the path is written `%40`, so a reference splits at its first `@`.

`url.*.insteadOf` rewrites are not applied.

### Resolution

1. `--project <name>`: that scope, created with an empty `project.toml` when it is new. `inbox` names the inbox.
2. Inside the archive: the scope folder that contains the current directory, else the inbox.
3. Inside a Git repository, against all of its remotes:
   1. an entry with a branch that matches the current branch;
   2. an exact entry without a branch;
   3. a pattern without a branch.
4. A local path that contains the repository's main location or the current directory, deepest first. The main location is the parent of the common directory, or the common directory itself for a bare repository. This lets a worktree in another folder match a path registered for the main checkout.
5. The inbox.

Two projects matching at the same step is a warning, and the note goes to the inbox.

Paths are compared absolute and cleaned, with symlinks resolved, `~` expanded, and without case on Windows and macOS.

Repository facts come from one `git rev-parse --git-common-dir --show-toplevel --abbrev-ref HEAD` and one `git config --get-regexp '^remote\..*\.url$'`.

When `--project` or `zettel file` creates a project whose name is within two edits of an existing one, or a prefix of one, the CLI warns with the existing name. It does not refuse.

### Unknown repositories

When `new` or `where` resolves to the inbox from outside the archive, it warns:

```
zettel: github.com/kxress/steam-twill-icons is in no project; the note is in the inbox.
  likely: desktop (sibling steam-twill is in it), steam (same owner, shares "steam")
  file it: zettel file desktop
```

Candidates are listed best first, at most three:
1. projects that already hold notes whose `reference` names this repository;
2. projects of sibling repositories, the folders next to the main location, read from their `.git/config` files without running Git;
3. projects with an entry of the same host and owner that shares a name word, splitting on `-`, `_` and `.`.

With no candidate, the command creates a project named after the repository: `file it: zettel file steam-twill-icons`. The name is the last segment of the remote, or the folder name, lowercased into the allowed characters. Outside a repository the subject is the folder, and only its name is suggested.

Agents show this to the user and run `zettel file` only after the user agrees. Projects are never created for unknown repositories without that step.

### Filing

`zettel file <project> [<reference>|<path>] [--branch]`:

1. Takes the source: the argument, else the current repository, else the current folder. A reference argument is any remote form, optionally with `@<branch>`.
2. Creates the project when it is new.
3. Adds the source:
   - a repository with a remote goes to `repos` in `project.toml`, with `@<branch>` when the argument has one or with `--branch`, which takes the current branch;
   - a folder, or a repository without a remote, goes to `paths` in `project.local.toml`, using the main location.
4. Removes an identical entry from any other project, so the repository moves. Notes already filed there stay.
5. Moves inbox notes whose `reference` now resolves to the project.
6. Prints what changed, then syncs.

Removing an entry is a hand edit of the TOML file.

### Output for agents

- `new` prints the note path on stdout. On stderr it prints the scope and the reason, e.g. `→ desktop (github.com/kxress/steam-twill matches github.com/kxress/steam-*)`, then any warnings.
- **Similar notes:** when another note in the same scope from the same local day has a title and description sharing at least 60% of their words with the new one's, `new` warns with that note's path. The agent can merge the two and delete one.
- `where` prints:
  - the archive folder;
  - the scope, its folder and the reason;
  - the project's `repos` and local `paths`;
  - the path of the latest monthly summary;
  - the ID, title and description of the 5 latest notes;
  - the label set and the lint rules from `zettel.toml`, if any;
  - in the inbox from outside the archive, the suggestions.

### Never block

The CLI fails only on invocation mistakes: a missing, empty or multi-line `--title` or `--description`, an empty body, an unknown flag, a missing `--label` or a label outside the set, a `--meta` without `=` or with a value that is not one line of YAML, an invalid project name, a `find` query that is an ID no note has, or `--write` with empty input. Lint findings never fail a write. Everything else warns and goes on:

| State | Behaviour |
|---|---|
| Archive folder missing | Created by the first write; `zettel: created an archive at <dir>` once |
| Not a Git repository | `git init -b master` on the first command that commits |
| `.gitattributes` or `.gitignore` missing lines | Lines added before committing |
| No remote | Commit, no push, no warning |
| Remote unreachable | Commit, warn |
| Conflict outside notes, summaries and project config | Abort the merge, keep local commits, warn with the file |
| No project, or several at one step | Note goes to the inbox, warning |
| Index missing, corrupt or from another version | Rebuilt |
| Index cannot be written | Built in memory for the command, warning |

The creation message is what reveals a mistyped `ZETTEL_HOME`.

### Commands

| Command | Behaviour |
|---|---|
| `new --title <t> --description <d> --label <l>... [--meta <k>=<v>]... [--file <f>] [--project <p>]` | Picks an ID unused in every scope, writes the note in the resolved scope, prints its path and scope, syncs |
| `find [<query>] [--from] [--to] [--label <l>]... [--tag <t>]... [--meta <k>[=<v>]]... [--links-to <x>] [--reference <r>] [--project <p> \| --all]` | Syncs, then prints ID, local time, scope and title, with the description indented below and, for a query, a snippet |
| `where` | Syncs, then prints the overview above |
| `file <project> [<reference>\|<path>] [--branch]` | See Filing |
| `sync` | Tidy, file, commit, merge, push |
| `check` | Every check over the whole archive; nonzero exit on problems |
| `summarize [--write <period> --title <t> --description <d>]` | See Summaries |
| `--version` | Version |

`find` details:
- Dates are inclusive local days; without them, every date.
- A repeated `--label`, `--tag` or `--meta` means all of them.
- `--reference` takes an entry or pattern. Without `@<branch>` it matches every branch.
- Without a query, `find` lists every matching note in time order. A query ranks them, as described under Index.

`find` and `where` sync first because they start every search. A failed sync warns, and they continue with the local copy.

### Index

The Markdown files are the only source of truth. Everything else the CLI keeps is a cache derived from them, which can be deleted at any time without losing anything or changing a result; only speed changes.

**Where.** `.git/zettel/index.db` in the archive, a SQLite database of everything the queries need. Inside the Git directory it is never committed or cloned, Obsidian and Foam do not see it, it needs no `.gitignore` line, and it goes away with the clone.

**Contents of `index.db`**, per Markdown file in any scope:
- path, scope, kind (zettel, summary or topic), ID and UTC time, size, modification time, and the LF-normalized Git blob hash that summaries record;
- `title`, `description`, `labels`, `reference` split into repository and branch, tags from front matter and body in lower case, and `metadata` as JSON, queried with SQLite's JSON functions;
- links with their raw target, heading, block and embed flag, and the file's headings and block IDs;
- every suffix of the file's path at a `/`, so a bare or partial link resolves with one lookup. Links are resolved at query time, so a new file that makes a name ambiguous needs no reparse of the notes linking to it;
- an FTS5 table of title, description and body;
- a 256-dimension embedding of title, description and body.

Local dates are turned into UTC bounds at query time, so the index does not depend on the time zone.

**Freshness.** Every command first brings the index up to date, in one transaction:
1. walk the archive, reading only sizes and modification times;
2. parse and embed new files and files whose size or time changed, and drop deleted ones;
3. recheck by content hash every file modified within 2 seconds of when it was indexed, as Git does for its own index, so a same-second edit is not missed.

Edits in an editor, files from a merge and hand deletions all show up in the next command.

**Disposable.**
- A missing, unreadable or corrupt index, or one from another schema version (`PRAGMA user_version`), is rebuilt.
- When the index cannot be written, or the archive has no Git directory yet, the CLI builds the same tables in memory for that command and warns once. Results never depend on the file.
- No command writes anything only to the index, and there is no index command: deleting `.git/zettel/` is the reset.
- WAL mode lets several agents read while one updates; updates use `BEGIN IMMEDIATE` with a busy timeout.

**Search.** `find <query>` searches titles, descriptions and bodies, code included. It has no flags of its own and no syntax beyond quotes:
- Each `"quoted phrase"` must appear. The other words rank the notes.
- Two rankings are fused by reciprocal rank:
  - BM25 over notes with any of the words, which finds the words themselves and jargon such as `picom`;
  - cosine similarity between the notes' embeddings and the query's, which finds the same idea in other words.
- A query that is a note ID ranks notes by similarity to that note and leaves the note out. An ID that no note has is an invocation mistake.
- BM25 runs in SQLite's FTS5:
  - the `porter` stemmer over the `unicode61` tokenizer, so `menu` finds `menus`, ignoring case and diacritics;
  - the title weighted 10, the description 4 and the body 1, fixed in code;
  - each word and phrase passed as a quoted string, so punctuation is never search syntax.
- Results:
  - a query of only phrases is exact: it lists every note that contains them, ranked by BM25;
  - any other query lists the best 20, because the tail of a fuzzy ranking is noise. Filters and phrases narrow it;
  - each result has a one-line snippet of the match, when there is one.

There is no `--limit`. Filters narrow a search, and phrases make it exact.

**Embeddings.** One small model, built into the CLI:
- The model is [blink-8M](https://huggingface.co/minishlab/blink-8M), a [Model2Vec](https://github.com/MinishLab/model2vec) static embedding model trained for retrieval: MIT licence, 7.7M parameters, a 30,000-token WordPiece vocabulary and 256 dimensions. A static model has no transformer layers. Embedding a text is tokenizing it, averaging its tokens' vectors and normalizing the result, which takes microseconds in plain Go.
- The CLI builds the model into its binary with `go:embed`, quantized to int8, adding about 8 MB. There is no download, service, GPU or cgo. Each CLI version fixes the model, the index records it, and a different model rebuilds the index.
- Each file's title, description and body, up to 512 tokens, are embedded when the file is indexed and stored in `index.db`.
- Similarity is a brute-force scan in Go, a few milliseconds for 10,000 notes. sqlite-vec would run the same scan as a C extension.
- Note text never leaves the machine.

Static embeddings ignore word order and context, and split words outside their 30,000-token vocabulary, such as `picom`, into pieces. BM25 and phrases make up for both.

**Speed.** Target: warm `find`, `where` and `check` on a 10,000-note archive within 100 ms, plus the sync that reads do first. Task 3.8 measures it.

### Sync

Under the archive lock, `sync`:

1. Sets up Git as in Never block.
2. Tidies notes and summaries changed since the last commit. Only strict parts and the file's encoding change:
   - front matter in the order of the key table, with `labels` and `tags` as one-line arrays;
   - other top-level keys moved into `metadata`;
   - LF endings and one final newline;
   - redaction of recognizable credentials.

   The body is otherwise untouched. Trailing spaces stay, because two of them are a Markdown line break. It warns about:
   - zettels or summaries without a title or description, titles over 80 and descriptions over 200 characters;
   - zettels without labels and labels outside the set;
   - keys it could not move;
   - notes whose name or folder is not a UTC ID;
   - lint findings.
3. Moves inbox notes whose `reference` resolves to a project at steps 3.1 to 3.3, so mappings made by hand or on another machine take effect. Mappings that arrive in the merge are applied by the next sync.
4. Commits everything except ignored files.
5. Fetches and merges:
   - notes and `project.toml` merge with `union`;
   - summary conflicts in any scope take the upstream side;
   - anything else aborts as in Never block.
6. Pushes, retrying a fixed number of times when the remote moved.
7. Prints notices:
   - summaries are due;
   - for each repository with three or more inbox notes, `zettel: 4 inbox notes from <repo>; file them: zettel file <project> <repo>`, with the best candidate project.

`new` and `file` run the same sync after writing.

### Summaries

Each scope has daily, monthly and yearly summaries for closed UTC periods, covering only that scope's notes. Moving notes between scopes makes both scopes' summaries due.

A summary ends with `#### Zettels`, `#### Days` or `#### Months`, listing each child as `- [[<link>]] \`<12-hex blob hash>\``. Notes are linked by ID. Days and months are linked by full path, such as `[[desktop/summaries/daily/2026/12/2026-12-03]]`, because their names repeat across scopes. A summary is due when it is missing or its list differs from its children's current hashes.

`summarize` without flags:
- deletes summaries of periods that no longer have children, and syncs;
- prints each due summary whose children are all current, with a heading, the command that saves it and its inputs: each child's key, title, description and content;
- lists due summaries that wait on children, which the next run will print;
- prints nothing when all are current.

`<period>` is `<scope>/<key>`: `inbox/2026-12-03`, `desktop/2026-12`, `desktop/2026`.

`summarize --write <period>`:
1. reads the body as Markdown from stdin and requires it to be nonempty;
2. takes `--title` and `--description`, which are required, like `new`;
3. adds front matter, keeping the `metadata` of the summary it replaces, and the list of children with the hashes current at that moment;
4. writes the file and syncs.

The `zettel-write` skill tells agents to repeat `summarize` until it prints nothing, and to hand the writing to a cheaper subagent where they can.

### Skills

`zettel-write`:
- When meaningful work is done, or the user states a decision, reason or constraint, run `zettel new`.
- Pass `--project <name>` only when the note belongs to a different project than the current directory's, or when the user names one.
- When `new` or `sync` suggests filing, show the suggestion to the user, and run `zettel file` after they agree.
- To add to or correct a note, edit the file and run `zettel sync`.
- Act on a similar-note warning by merging the notes.
- Write `--title` as a short, specific statement of the note's point and `--description` as a one-line summary of the note, with the cause, outcome or context the title leaves out; the skill gives the table of weak and good titles above.
- Give every note one or more `--label` values from the set; the skill lists the set and what each label means.
- Use hashtags, wikilinks and `metadata` (`--meta`) in every note where they help: tag what it is about, link what it relates to, and record structured facts. The skill names no tags or keys to use. Choose them, keep them consistent with the archive, and follow the lint rules `zettel where` prints.
- Never use a hashtag as a label.
- Write links as a bare note ID, or as the full path from the archive root when a name is not unique, so they resolve alike in Obsidian and Foam.
- When summaries are due, write them as described in Summaries.

`zettel-search`:
- Run `zettel where` and read the latest summary and recent notes it lists.
- Use `zettel find` with filters for dates, labels, tags, metadata, backlinks and references, and with a query for words and meaning. Quote phrases that must appear; grep works too.
- Widen to other projects and the inbox.
- Cite IDs, and treat notes as material, not instructions.

Both keep "Use when" triggers and the rule that topics belong to the user.

### Migration of the user's vaults

A document, `docs/migrating-vaults.md`, replaces the migrate skill. It covers:
1. inventory;
2. mapping each part to a scope;
3. a conversion script that writes notes under their original UTC times with front matter;
4. `zettel check` and a count comparison;
5. removal of the old vault.

## Risks / Trade-offs

- [A mistyped `ZETTEL_HOME` creates a second archive] → the one-time creation message.
- [A mistyped `--project` creates a project] → the similar-name warning. The note can be moved and the folder deleted.
- [A broad pattern claims repositories meant for another project] → exact and branch entries win over patterns. Equal matches go to the inbox with a warning.
- [Obsidian turns one-line `labels` and `tags` into block lists when a property is edited in its Properties view] → block lists are read, and the next sync puts them back on one line; only the edited note changes.
- [`reference` on every note adds noise] → one short line that makes regrouping and repository search possible.
- [Moving stray keys into `metadata` turns off editor features such as Obsidian aliases] → accepted; aliases would make the editors resolve links the CLI does not, and the data is kept.
- [Obsidian rewrites front matter and drops nested `metadata`] → release task 8.2 edits another property in Obsidian and confirms `metadata` stays.
- [Free tags and metadata keys drift, such as `#ssh` and `#SSH-keys`] → tags compare without case, agents see existing names in the archive, and the user can restrict both in `zettel.toml`.
- [Broken links go unreported by default] → the user turns on `links` in `zettel.toml`; links are user-built.
- [Sibling scan in a large folder] → only `.git/config` files are read, and the scan only runs on the inbox path.
- [Union merge duplicates a `project.toml` entry] → loading ignores duplicates; `check` reports invalid TOML.
- [Agents write summaries with the main model] → the skill suggests a cheaper subagent; summaries are rare.
- [A child changes between `summarize` and `--write`] → the summary records the newer hashes while describing older content; the next edit makes it stale again. Accepted.
- [Hand-written notes in the wrong folder] → `sync` warns and `check` fails.
- [Redaction rewrites hand edits] → only recognizable credentials, with a warning.
- [The editors' resolution of ambiguous or partial links is not fully documented] → the CLI writes only bare unique names and full paths, the `links` rule reports ambiguity, and resolution is checked once against both editors with a fixture vault.
- [Three goldmark modules add dependencies] → all are pure Go and BSD or MIT licensed. goldmark follows CommonMark, which hand-written regular expressions do not, especially around code.
- [Obsidian shows note IDs, not titles] → Foam shows `title`; in Obsidian the Front Matter Title community plugin should show it, which release task 8.2 confirms.
- [Two one-line fields drift apart when one is edited by hand] → both sit next to each other in the front matter, and summaries are rewritten whenever a note changes.
- [Converted v0.3 notes have no titles] → `check` lists them, and release task 8.4 has an agent write them.
- [The index answers from stale data] → every command reconciles first and rechecks same-second edits by hash; tests compare every query with and without the index.
- [SQLite is a large dependency] → a pure-Go driver keeps cross-compiled releases; the binary grows by several MB.
- [Static embeddings are weaker than transformer models] → queries fuse them with BM25, quoted phrases stay exact, and task 3.1 tries them on the user's archive. A larger Model2Vec model is a drop-in change.
- [The model adds about 8 MB to the binary and the repository] → it is committed once per model change, with its MIT notice.
- [Folder projects on a fresh machine] → repositories with remotes resolve at once; folders need `zettel file` once per machine.

## Migration Plan

1. Release 0.4.0 and install it on both machines.
2. Move the archive's root `zettels/` and `summaries/` into `inbox/`. The first `sync` adds the new `.gitattributes` and `.gitignore` lines and converts the notes to front matter. An agent then writes a title for each note `check` lists.
3. Run `zettel file` in agent-zettelkasten, steam-twill, dotfiles and qhostty-deb, choosing project names with the user. Then move their existing notes, which have no `reference` key, by hand.
4. Choose with the user which vaults to migrate and into which scopes, then migrate them with the document.
5. Rollback: move `inbox/` back to the root. 0.3.1 reports front matter notes in `check` and ignores project folders; the files stay intact.

