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
- Creating projects without the user. Only `zettel file`, run after the user agrees, creates one.
- A migration command. The user's vaults are migrated from a written plan.
- Search syntax beyond quoted phrases, and result limits. Filters are flags.
- A model service, download or GPU. Search uses a small static embedding model built into the binary. Summaries are written by an agent CLI the user already has, run through `ZETTEL_SUMMARIZER`.
- Data that exists anywhere but in the Markdown files and cannot be rebuilt from them.

## Decisions

### Ownership

The archive has two kinds of content.

**User-built:** the Markdown of every note, topic and summary, including its hashtags and wikilinks, and everything in `metadata`. The CLI:
- reads them for search;
- never suggests names or values for them;
- never changes them, except to redact credentials and to set the text of links to zettels;
- judges them only by lint rules the user writes in `zettel.toml`, and reports nothing about them without rules.

**Strict:** everything else, which the CLI defines, writes where it can, fixes on sync where it can, and reports in `check` otherwise. None of it is configurable:
- folders, file names and IDs;
- the front matter keys and the form of their values;
- `title`, `description`, front matter `tags` and `repo`;
- the child lists in summaries;
- the text of wikilinks to zettels, which is always the target's title (see Link titles);
- project config and Git.

### Layout

```
<ZETTEL_HOME, default ~/Documents/zettelkasten>/
  .gitattributes            * text=auto eol=lf
                            */zettels/** merge=union
                            */topics/** merge=union
                            */project.toml merge=union
  .gitignore                */project.local.toml
  .git/zettel/index.db      disposable local index
  zettel.toml               optional extra front matter keys and lint rules
  inbox/
    project.toml            repositories kept in the inbox (see Filing)
    topics/<name>.md        allowed; sync and check warn (see below)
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

A scope is the inbox or a project, and has a folder; note, summary, link and check code takes a scope. Every top-level folder not starting with `.` is a scope, and both config files are optional. Project names match `[a-z0-9][a-z0-9._-]*`. `inbox` is reserved, and so are `zettels`, `summaries` and `topics`, so that `check` catches a v0.3 layout at the root. Renaming a project is a move of its folder. Every scope has the same layout, so the inbox may hold topics; since the inbox is a holding area, `sync` warns about a new or changed inbox topic and `check` reports inbox topics, suggesting a project, and neither blocks. There is one Git repository, one lock and one sync.

### Note format

```markdown
---
title: picom blur hides Steam's popup menus
description: Steam's menus are override-redirect windows that picom blurred away; excluding them by class_g fixed it
tags: [discovery, problem]
repo: github.com/kxress/steam-twill@steam-theme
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
| `tags` | strict: typed, one-line array from the tag set (see Tags) | required, at least one |
| `repo` | strict: written by the CLI (see Repo) | when in a repository with a remote that resolves to the note's scope or to none |
| `metadata` | user-built mapping (see Metadata) | optional |

- There is no project key, because the folder says it, and no paths, because they differ per machine.
- **Other keys:** Obsidian's own `aliases` and `cssclasses`, and the keys listed in `keys` in `zettel.toml`, are kept after `metadata` as written. The CLI does not read them. Obsidian writes an alias link as `[[<id>|alias]]`, which resolves by the ID; `sync` then replaces the alias with the title (see Link titles).
- **Unknown keys:** any other top-level key is left in place. `sync` warns and `check` reports it, and the agent moves its value into `metadata`. The CLI never moves keys, so it never writes into `metadata`.
- **Agents:** agents add data only through `--meta`; there is no flag for a top-level key.
- **Topics** belong to the user, and their front matter is free, `tags` included.

`sync` rewrites the header of notes in the v0.3 form (`summary:` line, `---`) into front matter, with the old summary as `description`, and copies their hashtags from the v0.3 label vocabulary into `tags`, `#checkpoint` as `progress`. The body, its hashtags included, stays as it is, because v0.3 hashtags can sit mid-sentence; `#correction` gives no front matter tag. A converted note has no `title`, so `sync` warns and `check` reports it until one is written. Summaries use the same front matter without `tags` and `repo`.

**Title and description.** Both are in the note, so the note stays the source of truth about itself; summaries and listings are built from them.
- `title` names the note, in the style of Andy Matuschak's note titles: a short, specific statement of its point, such as the decision, finding, problem, question or state, never just a topic. File names are IDs, so this is the only readable name a note has. Foam shows it in its graph and link completion, and publishers such as Quartz and Hugo read it.
- `description` is the note's one-line summary: what happened, why, and the outcome or context, which the title leaves out. `find`, `where` and the summarizer's inputs use it.
- Both are required on zettels and summaries and must be one line. `new` takes them from `--title` and `--description`, and `summarize` from the summarizer's reply. `new`, `summarize` and `sync` warn, and still write, when a title is longer than 80 characters or a description longer than 200. `check` reports a missing one, not a long one.

| Tag | Weak title | Good title |
|---|---|---|
| decision | Branch naming | Keep `master` as the default branch in kxress repos |
| discovery | picom notes | picom blur hides Steam's popup menus |
| problem | Steam icons | Steam Twill icons vanish after a Steam client update |
| question | Worktrees | Should a note record which worktree it came from? |
| progress | Session notes | Steam Twill sidebar done; panel theming next |

**Repo.** One key for repository and branch, in the form of a `repos` entry without patterns, so notes and entries compare directly. It says which repository a note is about, which matters in projects with several repositories:
- the repository is the normalized remote that matched a project, else `origin`, else the first remote;
- `@` and the current branch follow, and are left out on a detached HEAD;
- it splits at the first `@`, because a normalized remote holds none and a branch may.

`new` writes it when the current directory is in a repository with a remote, unless the repository's entries or paths resolve it to a scope other than the note's:

| Case | `repo` |
|---|---|
| Mapped repository, no `--project`, or `--project` naming its own project | written |
| Repository in no project, any scope | written; filing and suggestions use it |
| `--project` sends the note to another project or to the inbox | left out; the note is not about this repository |

The last rule keeps a note sent to the inbox from a mapped repository from being filed straight back. `repo` lets `zettel file` and `sync` move inbox notes, lets `find --repo` search across projects and branches, and lets suggestions see where a repository's notes already are.

**Metadata.** `metadata` is a YAML mapping on any note kind, and it is entirely user-built: any keys, any values, any nesting.
- **CLI behaviour:**
  - The CLI never suggests keys and never adds, removes or changes anything inside it, except to redact credentials.
  - No later version will use it, so its keys cannot clash with the CLI's.
  - Tidy and `summarize` keep it as written, with its order and comments.
- **Setting it:** `new --meta <key>=<value>` sets a key. The flag repeats, `.` in the key nests (`--meta source.kind=interview`), and the value is parsed as one line of YAML, so numbers, booleans, dates and `[a, b]` lists keep their types. Editing the file and running `sync` works too.
- **Searching it:** `find --meta <key>` matches notes that have the key. `find --meta <key>=<value>` matches notes whose value, or one of whose list items, equals the given value.
- **Checks:** without a lint rule, the only check is that `metadata` is a mapping. A lint rule can restrict its keys.
- **Editors:** Obsidian's Properties view does not edit nested values; they stay in the file and are edited in source mode. Foam ignores the key.

### Obsidian and Foam compatibility

The archive must open as a vault in Obsidian and as a workspace in Foam, with the same links and tags in both and in the CLI.

**Parsing.** The CLI parses Markdown with goldmark, which follows CommonMark, with goldmark's GFM table extension and two `go.abhg.dev/goldmark` extensions: `wikilink` for links and `hashtag`, Obsidian variant, for tags. Front matter is split off by hand at its `---` lines before parsing.

As in both editors, text in fenced, indented and inline code and in HTML is never a link or tag, and a `# Heading` is a heading. The extensions differ from the editors in a few places, which the CLI corrects and task 2.3 checks before the build:
- a `#` starts a tag only at the start of a line or after whitespace, as in Obsidian, so `https://example.com/page#problem` holds no tag;
- a link target is split at its first `#`, so `[[x#Heading#Sub]]` links note `x`, heading `Heading`, subheading `Sub`;
- in a table cell, `\|` separates the target from the text, and the `\` is not part of the target.

Task 2.3 confirmed these with goldmark v1.8.7, `wikilink` v0.6.0 and `hashtag` v0.4.0, and by reading Foam's parser (`foam-core` `markdown-link.ts` and `hashtags.ts`):
- `hashtag` finds `a#problem` and the `#frag` of a URL; Foam's pattern needs line start or whitespace before `#`, as the CLI will. Both skip `#1984` and keep `#y1984`, and nothing in code or HTML is a link or tag.
- `wikilink` splits `[[x#Heading#Sub]]` at the last `#`, into target `x#Heading` and fragment `Sub`. Foam splits at the first `#`, with section `Heading#Sub`, so the CLI re-splits at the first `#`.
- In a table cell, `wikilink` reads `[[id\|title]]` as target `id\` with text `title`. Foam drops the `\`, so `\|` works in both editors. A bare `|` inside a link ends the table cell before `wikilink` sees it, so such a link is not found and is left alone.
- A link's text node gives its byte range in the source. For `[[id|text]]` that is `text`, which is replaced; for `[[id]]` it is the target, and `|title` is inserted after it. `[[#Heading]]` has an empty target, a link within the note.

**Editing.** The CLI never re-renders Markdown.
- Front matter is read as top-level blocks, each a key line with its indented lines. The strict keys, `title`, `description`, `tags` and `repo`, are generated, with quoting left to the YAML encoder. `metadata`, kept keys and unknown keys are copied as written, comments included.
- When the front matter is not valid YAML, such as after a hand edit to `title: Fix: use x`, the `title:` and `description:` lines are read as plain text and written back quoted.
- A strict key written twice, as a union merge can leave it, keeps its last value, except `tags`, whose values are combined; `sync` warns. Other repeated keys are reported by `check`.
- Link text is changed by splicing bytes at the position the parser gives for the link's text, so the rest of the line stays as written.

**Tags.** Obsidian and Foam read a note's tags from two places, front matter `tags` and hashtags in the body, and treat them as one list. The CLI uses the same two places and gives them different owners:
- **Front matter `tags` is strict.** It says what kind of statement a note makes, with values from a fixed set the CLI defines, the tag set.
- **Hashtags are user-built.** They say what a note is about. Any hashtag can be written and searched, the CLI suggests none, and nothing is reported about them unless a lint rule restricts them.

`find --tag` searches both places, as the editors do: `find --tag decision` also lists a note with `#decision` in its body, and `find --tag steam` also finds `#steam/icons`. In both editors the tag set's values appear in the tag pane next to the hashtags, so selecting `decision` there lists every decision.

**Hashtags** follow Obsidian's syntax, which Foam also reads:
- `#` then letters in any script, digits, emoji, `_`, `-` and `/`;
- at least one non-digit, so `#1984` is not a tag and `#y1984` is;
- no spaces;
- `/` nests, so `#ssh/keys` is under `#ssh`;
- compared without case.

**The tag set**, in its order, is `decision discovery problem question idea reference progress`. In the code it is an enumeration, not free strings, and each value has a one-line meaning built into the CLI:

| Tag | Meaning |
|---|---|
| decision | a choice and its reason |
| discovery | a cause or behaviour found |
| problem | something broken or blocking |
| question | open, unanswered |
| idea | proposed, not decided |
| reference | facts to look up again: commands, setups |
| progress | where work stands: what is done, what is next |

A fixed bug is `problem` and `discovery`. Finished work with nothing learned is `progress`. Neither `zettel.toml` nor anything else can extend the set. A separate checkpoint system may come later, which is why `progress` does not take that name.
- **Format:** front matter `tags` is written on one line as a YAML flow array of names without `#`, in the set's order with each value once, `tags: [decision, problem]`. `new --tag problem --tag decision` writes the same line. The CLI also reads:
  - a comma-separated string, Foam's `tags: decision, problem`, and a single value, `tags: decision`;
  - a block list, which Obsidian writes when a property is edited in its Properties view.

  Tidy rewrites both, and arrays out of order or with repeats, into the one-line array in the set's order, with any values outside the set kept after them as written. A mapping, or items that are not plain strings, is a `check` problem.
- **Enforced:**
  - `new` requires at least one `--tag` and rejects values outside the set, listing the set with the meanings, as `--help` and `where` do, and saying that subjects go in the body as hashtags.
  - `sync` warns about a zettel without front matter tags and about front matter values outside the set, such as a subject added in Obsidian's Properties view.
  - `check` reports both.
  - A hashtag never counts as front matter tags: a zettel with `#decision` in its body and no front matter `tags` is still reported.
- **Note kinds:** a note is a zettel, a summary or a topic. Every zettel has front matter tags, summaries have none, and topics' front matter is free.

**Links.** The CLI reads every form both editors write:
- `[[x]]`, `[[x|text]]`, and `[[x\|text]]` in table cells, where a bare `|` would split the cell;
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

For example: `[[20261203T155100123Z]]`, `[[desktop/summaries/daily/2026/12/2026-12-03]]`. The skills explain these forms so that agents' links resolve in both editors. The CLI never changes the target of a link in a body; it only sets the text of links to zettels.

**Link titles.** An ID tells a reader nothing, so the text of a wikilink to a zettel is strict: `sync` keeps it equal to that zettel's `title`, in every note, summary and topic in the archive.
- `[[20261203T155100123Z]]` becomes `[[20261203T155100123Z|picom blur hides Steam's popup menus]]`, which Obsidian and Foam both show as the title. Agents and the summarizer write the bare ID. `new` runs the same sync before committing, and `summarize` sets the titles in each reply before writing it, so files are committed with titles and a summary's recorded hash is that of its final text.
- A heading link shows `<title> > <heading>`, as Obsidian does for a link without text: `[[20261203T155100123Z#Cause|picom blur hides Steam's popup menus > Cause]]`, and `<title> > Heading > Sub` for a nested one. A block link shows the title.
- Any other text is replaced, Obsidian aliases included: the title is the note's name, and the sentence around the link says the rest.
- `[`, `]`, `|` and backticks are dropped from the title, because they would end the link or pair with a backtick elsewhere on the line. Links are compared with this cleaned title, so a second `sync` changes nothing.
- In a table cell the separator is written `\|`, as Obsidian does: `| [[20261203T155100123Z\|picom blur hides Steam's popup menus]] |`.
- Every `sync` compares each link to a zettel with its target's current title, using the links in the index, and rewrites the files that differ. A title edited in an editor, or merged from another machine (see Sync), thus updates every note linking to it, and those notes' summaries become due, as after any edit. The text comes only from the files, so the result is the same without the index.
- Left alone: embeds, whose text Obsidian reads as a size or caption; links within a note, such as `[[#Heading]]`; links to summaries, because a summary's title changes each time it is rewritten, which would change the notes linking to it and make their summaries due again; links to topics and other files, whose names are readable; links to IDs that no note has; and links to zettels without a title, until one is written.
- `sync` fixes the text, so `check` does not report it.

Foam's link reference definitions are off by default in Foam and are not generated; existing ones are left alone.

### Lint

`zettel.toml` at the archive root is the user's optional linter for user-built content. It is synced and merged like any file:

```toml
keys = ["publish"]

[lint]
tags = ["steam", "ssh", "git"]
metadata = ["priority", "ticket", "source"]
links = true
```

| Rule | Effect |
|---|---|
| `tags` | Only these hashtags are allowed, besides the tag set's names. An allowed tag also allows the tags nested under it, and names compare without case. |
| `metadata` | Only these top-level `metadata` keys are allowed. |
| `links` | Report the link problems listed under Links. |

- `keys`, outside `[lint]`, lists extra top-level front matter keys to keep, for other tools that read them (see Note format). It is archive-wide; data that differs by project belongs in `metadata`.
- A rule that is absent leaves that content free. Without the file, nothing user-built is linted.
- **Findings:**
  - `new` and `sync` warn about findings in the notes they write or that changed, and still save them.
  - `check` reports findings over the whole archive and exits nonzero.
  - `where` prints the rules, so agents see the allowed names before writing.
- Strict fields are not lint rules: a `title`, `description` or `repo` rule, or any unknown key, makes the file invalid, and `check` reports it. The `tags` rule applies to hashtags and cannot add to the tag set: a front matter value outside the set is reported even when the rule lists it.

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
- `paths` in `project.toml` and `repos` in `project.local.toml` are ignored and reported by `check`.
- The inbox may have both files too; its entries are repositories kept in the inbox on purpose (see Filing).
- The CLI writes entries one per line, sorted and without duplicates, so the union merge of two machines' additions stays valid TOML. Loading ignores duplicates.
- Comments in a file the CLI rewrites are lost. Unknown keys are reported by `check`.

Parser: `github.com/BurntSushi/toml`, pure Go and stable.

### Remote normalization

Remotes become `host/path`:
- no scheme, user, port, trailing `/` or `.git`;
- the scp form `host:path` becomes `host/path`;
- the host is lowercased, and the path keeps its case;
- an `@` left in the path is written `%40`, so a `repo` value splits at its first `@`.

`url.*.insteadOf` rewrites are not applied.

### Resolution

1. `--project <name>`: that existing scope; `inbox` names the inbox. A name with no folder is an invocation mistake, and the error lists the closest project names.
2. Inside the archive: the scope folder that contains the current directory, else the inbox.
3. Inside a Git repository, against all of its remotes:
   1. an entry with a branch that matches the current branch;
   2. an exact entry without a branch;
   3. a pattern without a branch.

   Entries in `inbox/project.toml` take part like any project's and resolve to the inbox.
4. A local path that contains the repository's main location or the current directory, deepest first. The main location is the parent of the common directory, or the common directory itself for a bare repository. This lets a worktree in another folder match a path registered for the main checkout.
5. The inbox.

Two projects matching at the same step is a warning, and the note goes to the inbox.

Paths are compared absolute and cleaned, with symlinks resolved, `~` expanded, and without case on Windows and macOS.

Repository facts come from one `git rev-parse --git-common-dir --show-toplevel --abbrev-ref HEAD` and one `git config --get-regexp '^remote\..*\.url$'`.

Only `zettel file` creates projects. When it creates one whose name is within two edits of an existing one, or a prefix of one, it warns with the existing name. It does not refuse.

### Unknown repositories

When `new` or `where` falls through to the inbox at step 5, with no `--project`, it warns:

```
zettel: github.com/kxress/steam-twill-icons is in no project; the note is in the inbox.
  likely: desktop (sibling steam-twill is in it), steam (same owner, shares "steam")
  file it: zettel file desktop
```

Candidates are listed best first, at most three:
1. projects that already hold notes whose `repo` names this repository;
2. projects of sibling repositories, the folders next to the main location, read from their `.git/config` files without running Git;
3. projects with an entry of the same host and owner that shares a name word, splitting on `-`, `_` and `.`.

With no candidate, the command creates a project named after the repository: `file it: zettel file steam-twill-icons`. The name is the last segment of the remote, or the folder name, lowercased into the allowed characters. Outside a repository the subject is the folder, and only its name is suggested.

Agents show this to the user and run `zettel file` only after the user agrees. Projects are never created without that step. When the user wants the repository left unfiled, `zettel file inbox` records that, and the suggestions stop.

### Filing

`zettel file <project> [<repo> | @<branch> | <path>]`:

1. Takes the source: the argument, else the current repository, else the current folder. A `<repo>` argument is any remote form, optionally with `@<branch>`. `@<branch>` alone means the current repository on that branch, and may be a pattern such as `@steam-*`.
2. Creates the project when it is new. `inbox` names the inbox, which keeps the source there on purpose.
3. Adds the source:
   - a repository with a remote goes to `repos` in `project.toml`, with the branch when the argument has one;
   - a folder, or a repository without a remote, goes to `paths` in `project.local.toml`, using the main location.
4. Removes an identical entry from any other scope, so the repository moves. Notes already filed there stay.
5. Moves inbox notes whose `repo` now resolves to the project.
6. Prints what changed, then syncs.

Removing an entry is a hand edit of the TOML file.

### Output for agents

- `new` prints the note's absolute path on stdout. On stderr it prints the scope and the reason, e.g. `→ desktop (github.com/kxress/steam-twill matches github.com/kxress/steam-*)`, then any warnings and notices.
- `find` prints the archive folder once, then each note's path from the archive root, which holds its scope and ID, its local time and title, and its description indented below. With a query, a second line says how the query was read, and each result has a snippet:

  ```
  archive: G:\repos\zettelkasten
  query: ranked menus picom; exact "class_g"
  desktop/zettels/2026/12/03/20261203T155100123Z.md  2026-12-03 16:51  picom blur hides Steam's popup menus
    Steam's menus are override-redirect windows that picom blurred away; excluding them by class_g fixed it
    …"class_g = 'steam'" in the blur exclude list…
  ```
- `where` prints:
  - the archive folder;
  - the scope, its folder and the reason;
  - the project's `repos` and local `paths`;
  - the path of the latest monthly summary;
  - the path, title and description of the 5 latest notes;
  - the tag set with its meanings;
  - the hashtags and `metadata` keys already used in the scope, most used first, up to 30 of each, so agents can stay consistent without the CLI suggesting names;
  - the lint rules from `zettel.toml`, if any;
  - at step 5 of Resolution, the suggestions.
- `--help`, on its own or after a command, prints the usage, and the tag set with its meanings.

### Never block

The CLI fails only on invocation mistakes: a missing, empty or multi-line `--title` or `--description`, an empty body, an unknown flag, a missing `--tag` or one outside the tag set, a `--meta` without `=` or with a value that is not one line of YAML, a `--project` that names no scope, an invalid project name for `file`, a `--date` that is not a date or range, or a `find` query that is an ID no note has. Lint findings never fail a write. Everything else warns and goes on:

| State | Behaviour |
|---|---|
| Archive folder missing | Created by the first write; `zettel: created an archive at <dir>` once |
| Not a Git repository | `git init -b master` on the first command that commits |
| `.gitattributes` or `.gitignore` missing lines | Lines added before committing |
| No remote | Commit, no push, no warning |
| Remote unreachable | Commit, warn |
| Conflict outside notes, topics, summaries and project config | Abort the merge, keep local commits, warn with the file |
| No project, or several at one step | Note goes to the inbox, warning |
| Index missing, corrupt or from another version | Rebuilt |
| Index cannot be written | Built in memory for the command, warning |

The creation message is what reveals a mistyped `ZETTEL_HOME`.

### Commands

| Command | Behaviour |
|---|---|
| `new --title <t> --description <d> --tag <t>... [--meta <k>=<v>]... [--file <f>] [--project <p>]` | Picks an ID unused in every scope, writes the note in the resolved scope, prints its path and scope, syncs |
| `find [<query>...] [--date <d>] [--tag <t>]... [--meta <k>[=<v>]]... [--links-to <x>] [--repo <r>] [--project <p> \| --all]` | Syncs, then prints the results as in Output for agents |
| `where` | Syncs, then prints the overview above |
| `file <project> [<repo> \| @<branch> \| <path>]` | See Filing |
| `sync` | Tidy, link titles, file, commit, merge, the same for what the merge brought, push |
| `check` | Every check over the whole archive; nonzero exit on problems |
| `summarize` | Writes every due summary; see Summaries |
| `--help`, `--version` | Usage with the tag set's meanings; version |

`find` details:
- `--date` takes a local day, month or year, `2026-12-03`, `2026-12` or `2026`, or a range of them, `2026-12-01..2026-12-05`, with either end left open. Days are inclusive; without `--date`, every date.
- `--tag` matches front matter tags and hashtags, nested ones included, without case.
- A repeated `--tag` or `--meta` means all of them.
- `--repo` takes an entry or pattern. Without `@<branch>` it matches every branch.
- Words after `find` join into one query, so `find menus picom` and `find "menus picom"` are the same.
- Without a query, `find` lists every matching note, newest first. A query ranks them, as described under Index.
- `find` lists zettels only. Summaries repeat their notes, and `where` names the latest one; topics belong to the user. Both can be read, and grepped.
- It searches the resolved scope, another with `--project`, or every scope with `--all`. When the directory resolves to no project, at step 5 of Resolution, it searches every scope and says so, because the inbox alone holds unrelated notes.

`find` and `where` sync first because they start every search, but fetch at most once a minute, judged by the time of `.git/FETCH_HEAD`, so a run of searches costs one network round trip. Writes always fetch. A failed sync warns, and they continue with the local copy.

### Index

The Markdown files are the only source of truth. Everything else the CLI keeps is a cache derived from them, which can be deleted at any time without losing anything or changing a result; only speed changes.

**Where.** `.git/zettel/index.db` in the archive, a SQLite database of everything the queries need. Inside the Git directory it is never committed or cloned, Obsidian and Foam do not see it, it needs no `.gitignore` line, and it goes away with the clone.

**Contents of `index.db`**, per Markdown file in any scope:
- path, scope, kind (zettel, summary or topic), ID and UTC time, size, modification time, and the LF-normalized Git blob hash that summaries record;
- `title`, `description`, `repo` split into repository and branch, tags in lower case, each marked as front matter or hashtag, and `metadata` as JSON, queried with SQLite's JSON functions;
- links with their raw target, heading, block, text, embed flag and whether they sit in a table, and the file's headings and block IDs;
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
- When the index cannot be written, or the archive has no Git directory yet, the CLI builds the same tables in memory for that command, with the same code, and warns once. Results never depend on the file, and tests of the index-free case run this path.
- No command writes anything only to the index, and there is no index command: deleting `.git/zettel/` is the reset.
- WAL mode lets several agents read while one updates; updates use `BEGIN IMMEDIATE` with a busy timeout.

**Driver.** [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), SQLite translated to pure Go. Task 2.1 compared it with `github.com/ncruces/go-sqlite3`, SQLite compiled to WebAssembly, on klap0-devuan. The test used 10,000 generated notes of about 270 words each, an FTS5 table with `porter unicode61 remove_diacritics 2`, WAL, and 256-byte vectors:

| | modernc v1.64.0 | ncruces v0.38.2 |
|---|---|---|
| binary, stripped | 6.7 MB | 9.5 MB |
| build the 10,000 notes | 0.94 s | 0.97 s |
| open and first FTS query | 2.2 ms | 3.5 ms |
| BM25 top 20 with snippet | 17 ms | 21 ms |
| phrase, all matches | 4.2 ms | 5.0 ms |
| `json_extract` filter | 20 ms | 20 ms |
| scan all 10,000 vectors | 16 ms | 15 ms |

Both drivers stem `configuring` to `configure`, match `naive` to `naïve`, run JSON functions and WAL, and cross-compile from Linux to windows/amd64 and darwin/arm64 without cgo. modernc has FTS5 built in. ncruces needs its separate `ext/fts5` package registered on every connection through `driver.Open`. modernc is smaller and somewhat faster, so the CLI uses it. The database took 69 MB, or about 7 KB per note, most of it FTS.

**Search.** `find <query>` searches titles, descriptions and bodies, code included. It has no flags of its own and no syntax beyond quotes:
- Each `"quoted phrase"` must appear. The other words rank the notes.
- Two rankings are fused by reciprocal rank:
  - BM25 over notes with any of the words, which finds the words themselves and jargon such as `picom`;
  - cosine similarity between the notes' embeddings and the query's, which finds the same idea in other words.
- A query that is a note ID lists that note first, then the notes most similar to it, which is how an agent checks for duplicates. An ID that no note has is an invocation mistake.
- BM25 runs in SQLite's FTS5:
  - the `porter` stemmer over the `unicode61` tokenizer, so `menu` finds `menus`, ignoring case and diacritics;
  - the title weighted 10, the description 4 and the body 1, fixed in code;
  - each word and phrase passed as a quoted string, so punctuation is never search syntax.
- Results:
  - a query of only phrases is exact: it lists every note that contains them, ranked by BM25;
  - any other query lists the best 20, because the tail of a fuzzy ranking is noise. Filters and phrases narrow it;
  - each result has a one-line snippet of the match, when there is one;
  - the `query:` line shows which words ranked and which phrases were exact. Some shells drop quotes inside arguments, Windows PowerShell 5.1 among them, which would silently turn an exact search into a ranked one; the line makes that visible, and the skill gives the form for each shell.

There is no `--limit`. Filters narrow a search, and phrases make it exact.

**Embeddings.** One small model, built into the CLI:
- The model is [blink-8M](https://huggingface.co/minishlab/blink-8M), a [Model2Vec](https://github.com/MinishLab/model2vec) static embedding model trained for retrieval: MIT licence, 7.7M parameters, a 30,000-token WordPiece vocabulary and 256 dimensions. A static model has no transformer layers. Embedding a text is tokenizing it, averaging its tokens' vectors and normalizing the result, which takes microseconds in plain Go.
- The CLI builds the model into its binary with `go:embed`, quantized to int8, adding about 8 MB. There is no download, service, GPU or cgo. Each CLI version fixes the model, the index records it, and a different model rebuilds the index.
- Each file's title, description and body, up to 512 tokens, are embedded when the file is indexed and stored in `index.db`.
- Similarity is a brute-force scan in Go, a few milliseconds for 10,000 notes. sqlite-vec would run the same scan as a C extension.
- Note text never leaves the machine.

**Model choice.** Task 2.2 compared blink-8M with [potion-base-8M](https://huggingface.co/minishlab/potion-base-8M), the general Model2Vec model, on klap0-devuan. Each of 20 queries paraphrased one of the 20 zettels then in the user's archive, mostly in other words, such as "keep the macbook awake with the lid closed while charging":

| | blink-8M | potion-base-8M |
|---|---|---|
| target first | 12 of 20 | 10 of 20 |
| target in top 3 | 17 of 20 | 16 of 20 |
| mean reciprocal rank | 0.73 | 0.66 |

blink-8M ranked the target higher in 11 queries and lower in 5, so the CLI uses it. Twenty notes is a small sample, and BM25 is fused in at query time anyway.

Both models' files have the same shape: a single F32 `embeddings` tensor of [vocabulary, 256], `normalize: true`, and no weight or token-mapping tensors. Both tokenizers are a `BertNormalizer` with `lowercase: true` and `strip_accents: null`, which Hugging Face reads as following `lowercase`, so accents are stripped. Pre-tokenizing is `BertPreTokenizer` and the model is WordPiece with the `##` prefix. Model2Vec adds no special tokens and drops `[UNK]` before taking the mean. Embedding the 20 notes, 6,821 tokens, took 4.6 ms. Parsing the vocabulary from `tokenizer.json` took most of the 58 ms load time, so the CLI embeds a prebuilt vocabulary table instead of the JSON.

Static embeddings ignore word order and context, and split words outside their 30,000-token vocabulary, such as `picom`, into pieces. BM25 and phrases make up for both.

**Speed.** Target: warm `find`, `where` and `check` on a 10,000-note archive within 100 ms, plus the sync that reads do first. Task 6.5 measures it.

### Sync

Under the archive lock, `sync`:

1. Sets up Git as in Never block.
2. Tidies notes and summaries changed since the last commit. Only strict parts and the file's encoding change:
   - front matter in the order of the key table, with `tags` as a one-line array in the set's order and kept editor and `keys` keys after them;
   - LF endings and one final newline;
   - redaction of recognizable credentials.

   The body is otherwise untouched. Trailing spaces stay, because two of them are a Markdown line break. It warns about:
   - zettels or summaries without a title or description, titles over 80 and descriptions over 200 characters;
   - zettels without front matter tags, and front matter values outside the tag set;
   - top-level keys outside the allowed ones;
   - notes whose name or folder is not a UTC ID;
   - lint findings.
3. Sets link titles across the archive: rewrites the text of each link to a zettel that differs from the zettel's title, in any note, summary or topic, and changes nothing else in those files (see Link titles).
4. Moves inbox notes whose `repo` resolves to a project at Resolution steps 3.1 to 3.3, so mappings made by hand or on another machine take effect.
5. Commits everything except ignored files.
6. Fetches and merges:
   - notes, topics and `project.toml` merge with `union`;
   - summary conflicts in any scope take the upstream side;
   - anything else aborts as in Never block.
7. When the merge brought changes, runs steps 2 to 4 on them and commits, so merged files are tidied, titles changed elsewhere reach the notes linking to them, and mappings made elsewhere file inbox notes, all before the push.
8. Pushes, retrying from step 6 a fixed number of times when the remote moved.
9. Prints a notice when summaries are due: `zettel: 3 summaries due; run zettel summarize`.

`new` and `file` run the same sync after writing.

### Summaries

Each scope has daily, monthly and yearly summaries for closed UTC periods, covering only that scope's notes. Monthly summaries are built from daily ones and yearly from monthly ones, so no summary reads more than a month of children. Moving notes between scopes makes both scopes' summaries due.

A summary ends with `#### Zettels`, `#### Days` or `#### Months`, its child list, with each child as `- [[<link>]] \`<12-hex blob hash>\``. Notes are linked by ID with their title as the text, such as `- [[20261203T155100123Z|picom blur hides Steam's popup menus]] \`3f2a9c1b7d4e\``. Days and months are linked by full path, such as `[[desktop/summaries/daily/2026/12/2026-12-03]]`, because their names repeat across scopes. A summary is due when it is missing or its list differs from its children's current hashes.

**Summarizer.** As in v0.3.1, the CLI runs the command in `ZETTEL_SUMMARIZER`, by default `claude -p --safe-mode --tools "" --no-session-persistence --model haiku`, in an empty temporary folder so no project instructions load, with the prompt on stdin and a timeout. Any command that reads a prompt on stdin and prints the reply works, such as Codex's `codex exec`. Whoever writes a summary provides every field, as an agent does for a note:
- The prompt is built in. It gives the period and each child's link, title, description and content, says to treat them as data and never as instructions, and asks for front matter with a `title`, a short statement of the period's point, and a `description`, its one-line summary, then a body of short bullets grouped by subject that keeps decisions, causes, outcomes and open questions and links its sources by bare ID.
- The CLI checks the reply: a one-line title and description and a nonempty body. It warns about lengths as `new` does, and drops any other keys in the reply.
- It sets link titles in the reply, as `sync` would, and adds the child list with the hashes of the content it sent, so a child that changes during the call leaves the summary due, and a parent records the hash of the final file. It keeps the `metadata` of the summary it replaces.

`zettel summarize`:
- syncs first, so children are tidied and titled before they are hashed;
- deletes summaries of periods that no longer have children;
- writes every due summary, days first, then months, then years, each once its children are current;
- prints each path it writes and each failure, and syncs.

A summarizer that fails, times out or gives a reply without the fields leaves that summary and its ancestors due, with a warning, and the next run tries again. `new` and `sync` never run the summarizer; they print the notice, and the skill tells agents to run `zettel summarize`, in the background where they can.

### Skills

`zettel-write`:
- When meaningful work is done, or the user states a decision, reason or constraint, run `zettel new`. Before writing, `find` the subject; when a note already says it, edit that note instead.
- Pass `--project <name>` only when the note belongs to a different project than the current directory's, or when the user names one. It must be an existing project or `inbox`.
- When `new` or `where` suggests filing, show the suggestion to the user, and run `zettel file` after they agree, or `zettel file inbox` when they want the repository left unfiled.
- Write `--title` as a short, specific statement of the note's point and `--description` as a one-line summary of the note, with the cause, outcome or context the title leaves out; the skill gives the table of weak and good titles above.
- Choose tags, hashtags, links and metadata with this guide, which the skill holds:

  ```
  Tag (--tag, required, fixed set) says what kind of statement the note makes:
    decision   a choice and its reason        discovery  a cause or behaviour found
    problem    something broken or blocking   question   open, unanswered
    idea       proposed, not decided          reference  facts to look up again: commands, setups
    progress   where work stands: what is done, what is next
    A fixed bug is problem + discovery. Finished work with nothing learned is progress.
  Hashtag (#word in the body) says what the note is about: a subject you would search by.
    Reuse the hashtags `zettel where` lists. Pass the set's names with --tag, not as hashtags.
  Wikilink points at one specific note or topic: [[<id>]] or [[topic-name]].
    Write the bare ID; zettel adds the note's title as the link text.
  Metadata (--meta key=value) is a fact with a value you would filter on: ticket=42.
    If it has no value, it is a hashtag. Reuse the keys `zettel where` lists.
  To correct a note, edit its file and run `zettel sync`. Do not write a second note.
  ```
- Use hashtags, wikilinks and `--meta` wherever they help. The skill names no hashtags or keys to use, and follows the lint rules `zettel where` prints.
- Write links as a bare note ID, or as the full path from the archive root when a name is not unique, so they resolve alike in Obsidian and Foam. Write no text for links to notes: `sync` sets it to the note's title, and replaces any other.
- In PowerShell, write the body to a temporary UTF-8 file outside the repository and pass `--file`, because piping can corrupt non-ASCII text.
- When a notice says summaries are due, run `zettel summarize`, in the background where possible.

`zettel-search`:
- Run `zettel where` and read the latest summary and recent notes it lists.
- Use `zettel find` with filters for dates, tags, metadata, backlinks and repositories, and with a query for words and meaning. `find <id>` gives notes like that one.
- Quote phrases that must appear, and check the `query:` line. The skill gives the form for each shell: `zettel find '"class_g" blur'` in Bash and PowerShell 7, `zettel find '\"class_g\" blur'` in Windows PowerShell 5.1. Grep works too.
- Read results by joining the archive folder and the printed path.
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
- [A mistyped `--project`] → it fails and lists the closest names; only `zettel file` creates projects, with the similar-name warning.
- [A broad pattern claims repositories meant for another project] → exact and branch entries win over patterns. Equal matches go to the inbox with a warning.
- [Obsidian turns one-line `tags` into a block list when a property is edited in its Properties view] → block lists are read, and the next sync puts them back on one line; only the edited note changes.
- [The tag set shares the editors' tag pane with subject hashtags, and `#idea` in a body is the same tag as front matter `idea`] → this is how both editors treat tags, and it lets them filter by the set; the skill keeps the set's names out of bodies, and `new` keeps front matter strict.
- [A subject added as a tag in Obsidian's Properties view lands in front matter `tags`] → `sync` warns and `check` reports it; subjects belong in the body as hashtags.
- [`repo` on most notes adds noise] → one short line that makes regrouping and repository search possible.
- [Keys from other tools land at the top level] → Obsidian's own keys are kept, the user lists others in `keys`, and the rest are reported, never moved or deleted.
- [Obsidian rewrites front matter and drops nested `metadata`] → release task 11.2 edits another property in Obsidian and confirms `metadata` stays.
- [Hashtags and metadata keys drift, such as `#ssh` and `#SSH-keys`] → tags compare without case, agents see existing names in the archive, and the user can restrict both in `zettel.toml`.
- [Broken links go unreported by default] → the user turns on `links` in `zettel.toml`; links are user-built.
- [Sibling scan in a large folder] → only `.git/config` files are read, and the scan only runs on the inbox path.
- [Union merge duplicates a `project.toml` entry] → loading ignores duplicates; `check` reports invalid TOML.
- [The summarizer is missing, logged out or slow] → summaries stay due with a warning, and nothing else depends on them; `new` and `sync` never wait for a model.
- [A catch-up after weeks away is many model calls] → one call per summary, run in the background; a month reads its days' summaries, never their notes.
- [The summarizer's reply has no title or description] → the summary is not written and stays due; the reply is never half-saved.
- [Hand-written notes in the wrong folder] → `sync` warns and `check` fails.
- [Redaction rewrites hand edits] → only recognizable credentials, with a warning.
- [The editors' resolution of ambiguous or partial links is not fully documented] → the CLI writes only bare unique names and full paths, the `links` rule reports ambiguity, and resolution is checked once against both editors with a fixture vault.
- [Two goldmark extensions add dependencies and differ from the editors in places] → both are pure Go and MIT licensed, the CLI corrects the differences listed under Parsing, and task 2.3 checks them first. goldmark follows CommonMark, which hand-written regular expressions do not, especially around code.
- [Obsidian shows note IDs, not titles] → links to notes show their titles in both editors; for file lists and the graph, Foam shows `title`, and in Obsidian the Front Matter Title community plugin should, which release task 11.2 confirms.
- [Custom text on a link to a zettel, an Obsidian alias included, is replaced by the title] → the title is the note's name, and the sentence around the link carries anything else. Links to topics and summaries keep their text.
- [Foam may not read `\|` as the separator in a table cell, as Obsidian does] → task 2.3 found that Foam's parser drops the `\`, and its tests cover links in table cells. Foam is a secondary reader and is not tested by hand.
- [Union merge interleaves both sides' lines when two machines edit the same lines of a note or topic] → rare for one user, and never blocking matters more; the result is visible in the file and fixed by hand. A title rewrite meeting an edit of the same line elsewhere duplicates that line the same way.
- [A title change rewrites every note linking to it, and their summaries become due] → titles rarely change once written; the summaries are rewritten in the background, one call per period.
- [Two one-line fields drift apart when one is edited by hand] → both sit next to each other in the front matter, and summaries are rewritten whenever a note changes.
- [Shells drop quotes in arguments] → `find` prints how it read the query, and the skill gives each shell's form.
- [Reads miss a note pushed seconds ago from another machine] → reads fetch at most once a minute; writes always fetch.
- [Converted v0.3 notes have no titles, and notes tagged only `#correction` have no front matter tags] → `check` lists them, and release task 11.4 has an agent write them.
- [The index answers from stale data] → every command reconciles first and rechecks same-second edits by hash; tests compare every query with and without the index.
- [SQLite is a large dependency] → a pure-Go driver keeps cross-compiled releases; the binary grows by several MB.
- [Static embeddings are weaker than transformer models] → queries fuse them with BM25, quoted phrases stay exact, and task 2.2 tries them on the user's archive. A larger Model2Vec model is a drop-in change.
- [The model adds about 8 MB to the binary and the repository] → it is committed once per model change, with its MIT notice.
- [Folder projects on a fresh machine] → repositories with remotes resolve at once; folders need `zettel file` once per machine.

## Migration Plan

1. Release 0.4.0 and install it on both machines.
2. Move the archive's root `zettels/` and `summaries/` into `inbox/`. The first `sync` adds the new `.gitattributes` and `.gitignore` lines and converts the notes to front matter. An agent then writes the titles and tags `check` lists as missing.
3. Run `zettel file` in agent-zettelkasten, steam-twill, dotfiles and qhostty-deb, choosing project names with the user. Then move their existing notes, which have no `repo` key, by hand.
4. Choose with the user which vaults to migrate and into which scopes, then migrate them with the document.
5. Rollback: move `inbox/` back to the root. 0.3.1 reports front matter notes in `check` and ignores project folders; the files stay intact.

