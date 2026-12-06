## ADDED Requirements

### Requirement: Note format
A note SHALL be `zettels/<yyyy>/<mm>/<dd>/<id>.md` in a scope, its ID its UTC time to the millisecond as `yyyymmddThhmmssSSSZ`, and SHALL start with YAML front matter whose keys are `title`, `description`, `tags`, `repo` and `metadata`, in that order, then Obsidian's `aliases` and `cssclasses` and the `keys` listed in `zettel.toml`, kept as written, then a blank line and the body. `sync` SHALL warn and `check` SHALL report any other top-level key, and the CLI MUST NOT move it.

#### Scenario: Old header form
- **WHEN** a changed note starts with `summary: <text>` and a `---` line and its body ends with `#decision #checkpoint #correction`
- **THEN** `zettel sync` replaces the header with front matter holding that text as `description` and `tags: [decision, progress]`, leaves the body unchanged and warns that it has no `title`

#### Scenario: Editor key kept
- **WHEN** a changed note has a top-level `aliases: [ssh fix]`
- **THEN** `zettel sync` keeps it after `metadata` and reports nothing

#### Scenario: Key allowed by the user
- **WHEN** `zettel.toml` has `keys = ["publish"]` and a note has `publish: true`
- **THEN** nothing is reported

#### Scenario: Unknown key
- **WHEN** a changed zettel has a top-level `status: draft`
- **THEN** `zettel sync` commits the file with the key in place and warns, and `zettel check` reports it

#### Scenario: Topic front matter
- **WHEN** a topic has a top-level `status: draft`
- **THEN** nothing is reported, because topics belong to the user

### Requirement: Title and description
Zettels and summaries SHALL have a one-line `title`, a short statement of the note's point, and a one-line `description` that summarizes the note, both written as YAML strings and quoted when YAML would misread them. `zettel new` SHALL take them from `--title` and `--description`, and `zettel summarize` from the summarizer's reply. Both, and `sync`, SHALL warn, and still write, when a title is over 80 characters or a description over 200. `check` SHALL report a missing one.

#### Scenario: Title YAML would misread
- **WHEN** `zettel new` gets the title `#decision: keep master`
- **THEN** the front matter quotes it and it reads back unchanged

#### Scenario: Long title
- **WHEN** an agent runs `zettel new` with a 95-character `--title`
- **THEN** the note is written, the command exits zero and warns that the title is over 80 characters

#### Scenario: Missing title
- **WHEN** a zettel has a `description` and no `title`
- **THEN** `zettel check` reports it and exits nonzero

### Requirement: User-built content
The Markdown of notes, topics and summaries, including hashtags and wikilinks, and everything in `metadata` SHALL be user-built. The CLI MUST NOT change them, except to redact credentials, set link titles and convert the v0.3 form, MUST NOT suggest hashtags, link targets or metadata keys, and SHALL report nothing about them beyond their syntax unless a lint rule in `zettel.toml` asks.

#### Scenario: Hard line break kept
- **WHEN** a changed note has a line ending in two spaces
- **THEN** `zettel sync` keeps both spaces

#### Scenario: Ambiguous link left alone
- **WHEN** a note in `desktop` links to `[[2026-12-03]]`, that day has summaries in `desktop` and `inbox`, and `zettel.toml` has no `links` rule
- **THEN** `zettel sync` leaves the link unchanged and reports nothing

### Requirement: Front matter tags
Front matter `tags` on a zettel SHALL hold one or more values from the fixed, unconfigurable tag set `decision`, `discovery`, `problem`, `question`, `idea`, `reference`, `progress`, each with a built-in one-line meaning. Summaries SHALL have none, and topics' front matter is free. `new` SHALL require `--tag` and reject other values; `sync` SHALL warn and `check` SHALL report a zettel without front matter tags or with others. Hashtags MUST NOT count as front matter tags.

#### Scenario: Tagged note
- **WHEN** an agent runs `zettel new` with `--tag problem --tag decision`
- **THEN** the front matter holds `tags: [decision, problem]`

#### Scenario: Value outside the set
- **WHEN** an agent runs `zettel new` with `--tag decisions`
- **THEN** no note is written, the command exits nonzero and lists the set with each value's meaning

#### Scenario: Subject passed as a tag
- **WHEN** an agent runs `zettel new` with `--tag decision --tag steam`
- **THEN** no note is written, the command exits nonzero, lists the set and says to write `#steam` in the body

#### Scenario: No tag
- **WHEN** an agent runs `zettel new` without `--tag`
- **THEN** no note is written, the command exits nonzero and lists the set

#### Scenario: Hand-written zettel with only hashtags
- **WHEN** a changed zettel has no front matter `tags` and `#decision` in its body
- **THEN** `zettel sync` commits it and warns, and `zettel check` reports it

#### Scenario: Subject added in Obsidian
- **WHEN** a changed zettel has `tags: [decision, steam]`
- **THEN** `zettel sync` keeps both values and warns about `steam`, and `zettel check` reports it

#### Scenario: Topic tags
- **WHEN** a topic file has `tags: [draft, steam]` in its front matter
- **THEN** nothing is reported

### Requirement: Front matter tag format
The CLI SHALL write front matter `tags` on one line as a YAML flow array, `[a, b]`, with the set's values in its order and each once, and any other values after them as written. It SHALL also read a comma-separated string, a single value and a block list, and `zettel sync` SHALL rewrite them in changed zettels into that form. `zettel check` SHALL report `tags` when it is a mapping or holds items that are not plain strings.

#### Scenario: Comma-separated tags
- **WHEN** a changed zettel has `tags: decision, problem`, as Foam writes them
- **THEN** `zettel find --tag problem` lists it and `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Block list from Obsidian
- **WHEN** a changed zettel has `tags` as a block list of `decision` and `idea`
- **THEN** both are read and `zettel sync` rewrites the value to `[decision, idea]`

#### Scenario: Tags out of order
- **WHEN** a changed zettel has `tags: [problem, decision, problem]`
- **THEN** `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Tags that are not strings
- **WHEN** a zettel has `tags: {kind: decision}`
- **THEN** `zettel check` reports that `tags` must be a list of names

### Requirement: Repo key
`zettel new` SHALL add `repo` when the current directory is in a Git repository with a remote, unless the repository's entries or paths resolve it to a scope other than the note's: the normalized remote that matched a scope, else `origin`, else the first remote, then `@` and the current branch, left out on a detached HEAD. A `repo` value SHALL have the form of a project entry without patterns, split into repository and branch at its first `@`.

#### Scenario: Note from a worktree
- **WHEN** an agent creates a note in a worktree of `github.com/kxress/dotfiles` on branch `steam-theme`
- **THEN** the front matter holds `repo: github.com/kxress/dotfiles@steam-theme`

#### Scenario: Detached HEAD
- **WHEN** an agent creates a note in a checkout of `github.com/kxress/dotfiles` with a detached HEAD
- **THEN** the front matter holds `repo: github.com/kxress/dotfiles`

#### Scenario: Branch with a slash
- **WHEN** an agent creates a note on branch `feature/icons` of `github.com/kxress/x`
- **THEN** the front matter holds `repo: github.com/kxress/x@feature/icons`, which the entry `github.com/kxress/x@feature/*` matches

#### Scenario: Folder without Git
- **WHEN** an agent creates a note with `--tag idea` in a folder that is not in a repository
- **THEN** the front matter holds only `title`, `description` and `tags`

#### Scenario: Note sent to another scope
- **WHEN** an agent in a clone of `github.com/kxress/dotfiles`, which resolves to project `dotfiles`, runs `zettel new --project inbox`
- **THEN** the note has no `repo` key and later syncs leave it in the inbox

#### Scenario: Unmapped repository
- **WHEN** an agent in an unmapped clone of `github.com/kxress/scratch` runs `zettel new --project desktop`
- **THEN** the note in `desktop` holds `repo: github.com/kxress/scratch@<branch>`

### Requirement: Custom metadata
Any note MAY carry `metadata`, a user-built YAML mapping with any keys, values and nesting. `zettel new --meta <key>=<value>` SHALL set keys, nesting at `.` and parsing the value as one line of YAML. Otherwise the CLI MUST NOT add, remove or change anything in it, except to redact credentials, and SHALL keep it when rewriting front matter. `zettel check` SHALL report a `metadata` that is not a mapping.

#### Scenario: Metadata from the command line
- **WHEN** an agent runs `zettel new` with `--meta ticket=42 --meta source.kind=interview`
- **THEN** `metadata` holds `ticket: 42` as a number and a `source` mapping with `kind: interview`

#### Scenario: Metadata kept
- **WHEN** a changed note has `metadata` holding `priority: high` and a nested `source` mapping, and `zettel sync` tidies it
- **THEN** the mapping is unchanged, with its key order, and nothing is reported

#### Scenario: Metadata that is not a mapping
- **WHEN** a note has `metadata: draft`
- **THEN** `zettel check` reports that `metadata` must be a mapping

#### Scenario: Summary rewritten
- **WHEN** a summary carries `metadata` and `zettel summarize` writes a new version of it
- **THEN** the new file keeps that `metadata`

### Requirement: Markdown parsing
The CLI SHALL read front matter, links and tags with a CommonMark parser and MUST NOT find links or tags in fenced, indented or inline code or in HTML, as Obsidian and Foam do not.

#### Scenario: Tag in a code block
- **WHEN** a note has `#idea` only inside a fenced code block
- **THEN** no tag is found

#### Scenario: Link in inline code
- **WHEN** a note has `` `[[missing]]` ``
- **THEN** no link is found and nothing is reported

### Requirement: Hashtags
A hashtag SHALL follow Obsidian's syntax, which Foam also reads: `#` at a line start or after whitespace and a name of letters, digits, emoji, `_`, `-` and `/`, with a non-digit, no spaces, `/` for nesting, compared without case. Hashtags are user-built: any SHALL be accepted without a warning unless a lint rule restricts them. `zettel find --tag` SHALL match front matter tags and hashtags alike, as Obsidian and Foam do.

#### Scenario: Free hashtag
- **WHEN** a changed note contains `#steam-icons`
- **THEN** the tag is found and nothing is reported

#### Scenario: URL fragment
- **WHEN** a note contains `https://example.com/page#problem`
- **THEN** no tag is found

#### Scenario: Digits only
- **WHEN** a note contains `#1984`
- **THEN** no tag is found

#### Scenario: Nested tag
- **WHEN** a note contains `#Steam/icons`
- **THEN** `zettel find --tag steam` lists the note

#### Scenario: Hashtag with a name from the set
- **WHEN** a zettel has `tags: [idea]` and its body contains `#decision`
- **THEN** `zettel find --tag decision` lists it and nothing is reported

### Requirement: Links
The CLI SHALL read `[[x]]` with optional `#Heading`, `#^block` and `|text`, and `![[x]]` embeds. A target starting with `/` or with `./` or `../` SHALL be a path from the archive root or from the note; any other SHALL resolve to the one file whose root path ends with it at a `/`, ignoring case and with `.md` optional, else to a folder with `index.md` or `README.md`. Broken and ambiguous links and missing headings and blocks SHALL be reported only under the `links` lint rule.

#### Scenario: Broken link
- **WHEN** `zettel.toml` turns on `links` and a changed note links to an ID that no note has
- **THEN** `zettel sync` warns and `zettel check` reports it

#### Scenario: Broken link without the rule
- **WHEN** `zettel.toml` has no `links` rule and a note links to an ID that no note has
- **THEN** neither `zettel sync` nor `zettel check` reports it

#### Scenario: Topic in another project
- **WHEN** a note in `inbox` links to `[[desktop/topics/reporting]]` and that file exists
- **THEN** the link resolves

#### Scenario: Ambiguous link
- **WHEN** `links` is on and a note in `inbox` links to `[[reporting]]` while both `desktop/topics/reporting.md` and `steam/topics/reporting.md` exist
- **THEN** `zettel check` reports the link with both targets

#### Scenario: Missing heading
- **WHEN** `links` is on and a note links to `[[20261203T155100123Z#Cause]]`, which has no `Cause` heading
- **THEN** `zettel sync` warns and `zettel check` reports it

#### Scenario: Link text in a table
- **WHEN** a table cell holds `[[20261203T155100123Z\|text]]`
- **THEN** the link resolves to that note with the text `text`

#### Scenario: Block link and embed
- **WHEN** a note has `![[20261203T155100123Z#^fix]]` and that note has a line ending in `^fix`
- **THEN** the link resolves

### Requirement: Portable links
Links the CLI writes SHALL be a bare name when it is unique in the archive, otherwise the full path from the archive root without a leading `/` or `.md`, which Obsidian and Foam resolve alike. The CLI MUST NOT change the target of a link in a body.

#### Scenario: Month lists its days by path
- **WHEN** `zettel summarize` writes the `desktop/2026-12` summary and `2026-12-03` also has an `inbox` summary
- **THEN** the summary links that day as `[[desktop/summaries/daily/2026/12/2026-12-03]]`

### Requirement: Link titles
`zettel sync`, which `new` and `summarize` run, SHALL set the text of every wikilink to a zettel, in any note, summary or topic, to its `title`, as `[[<target>|<title>]]`, adding ` > <heading>` for a heading link. It SHALL replace other text, drop `[`, `]`, `|` and backticks from the title, write `\|` in table cells, and leave alone embeds, links within a note, links to other files or missing IDs, and links to zettels without a title. `zettel check` MUST NOT report link text.

#### Scenario: Agent links by ID
- **WHEN** an agent runs `zettel new` with a body linking `[[20261203T155100123Z]]`
- **THEN** the committed note links `[[20261203T155100123Z|picom blur hides Steam's popup menus]]`

#### Scenario: Title changed
- **WHEN** the title of `20261203T155100123Z` is edited by hand and `zettel sync` runs
- **THEN** every note, summary and topic linking to it shows the new title, and the summaries of the changed notes are due

#### Scenario: Other text replaced
- **WHEN** a note links `[[20261203T155100123Z|this fix]]`
- **THEN** `zettel sync` replaces `this fix` with the title

#### Scenario: Heading link
- **WHEN** a note links `[[20261203T155100123Z#Cause]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z#Cause|picom blur hides Steam's popup menus > Cause]]`

#### Scenario: Block link
- **WHEN** a note links `[[20261203T155100123Z#^fix]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z#^fix|picom blur hides Steam's popup menus]]`

#### Scenario: Link in a table
- **WHEN** a table cell holds `[[20261203T155100123Z]]`
- **THEN** `zettel sync` writes `[[20261203T155100123Z\|picom blur hides Steam's popup menus]]`, so the cell stays whole

#### Scenario: Links left alone
- **WHEN** a note has `![[20261203T155100123Z]]`, `[[#Cause]]`, `[[desktop/topics/reporting]]`, `[[desktop/summaries/daily/2026/12/2026-12-03]]` and a link to an ID that no note has
- **THEN** `zettel sync` leaves all five unchanged

### Requirement: Lint rules
An optional synced `zettel.toml` at the archive root MAY hold `keys` and a `[lint]` table with `tags`, the allowed hashtags, each also allowing those nested under it, compared without case, the tag set always allowed; `metadata`, the allowed top-level `metadata` keys; and `links = true`. A missing rule SHALL leave that content free. `new` and `sync` SHALL warn about findings and still save; `check` SHALL report them. Any other key SHALL make the file invalid.

#### Scenario: Hashtag outside the rule
- **WHEN** `zettel.toml` has `tags = ["steam", "ssh"]` and an agent writes a note with `#git`
- **THEN** `zettel new` writes the note, exits zero, and warns about `#git` with the allowed tags

#### Scenario: Nested allowed tag
- **WHEN** `zettel.toml` has `tags = ["steam"]` and a note has `#Steam/icons`
- **THEN** nothing is reported

#### Scenario: No lint file
- **WHEN** the archive has no `zettel.toml` and a note has `#anything` and `metadata` key `whatever`
- **THEN** nothing is reported

#### Scenario: Metadata key outside the set
- **WHEN** `zettel.toml` has `metadata = ["ticket"]` and a note's `metadata` has `priority`
- **THEN** `zettel check` reports `priority` with the allowed keys and exits nonzero

#### Scenario: Rule for a strict field
- **WHEN** `zettel.toml` has `repo = ["github.com/kxress/*"]` under `[lint]`
- **THEN** `zettel check` reports the file as invalid

#### Scenario: Rule does not extend the tag set
- **WHEN** `zettel.toml` has `tags = ["draft"]` and a zettel has `tags: [draft]` in its front matter
- **THEN** `zettel check` reports `draft` as outside the tag set

### Requirement: Search
`zettel find` SHALL accept, combined with `--date` and scope: `--tag`, repeatable with all required, matching front matter tags and hashtags without case and including nested ones; `--meta <key>[=<value>]`, repeatable, matching a `metadata` key, nested at `.`, whose value or one of its list items equals the value; `--links-to <target>`, resolved like a link; and `--repo <entry>`, matching a note's `repo` like a project entry.

#### Scenario: Backlinks across projects
- **WHEN** an agent runs `zettel find --all --links-to 20261203T155100123Z`
- **THEN** every note in any scope that links to that ID is listed

#### Scenario: Notes from one repository
- **WHEN** an agent runs `zettel find --all --repo github.com/kxress/dotfiles`
- **THEN** notes from every branch of that repository are listed from every scope

#### Scenario: Notes from some branches
- **WHEN** an agent runs `zettel find --all --repo github.com/kxress/dotfiles@steam-*`
- **THEN** only notes whose `repo` has a branch matching `steam-*` are listed

### Requirement: Search query
`zettel find <query>...` SHALL join its words into one query and search titles, descriptions and bodies, code included. Each quoted phrase MUST appear. The other words SHALL rank notes by fusing, by reciprocal rank, BM25 with English stemming, weighting title over description over body, and the cosine similarity of embeddings. Punctuation MUST NOT be read as syntax. It SHALL print how it read the query, and a snippet per result.

#### Scenario: Words in any order
- **WHEN** a note's body says `picom blur hides the menus` and an agent runs `zettel find "menus picom"`
- **THEN** the note is listed with a snippet

#### Scenario: Stemmed words
- **WHEN** a note says `menus` and an agent runs `zettel find menu`
- **THEN** the note is listed

#### Scenario: Same meaning, other words
- **WHEN** a note's title is `picom blur hides Steam's popup menus` and an agent runs `zettel find "context menus disappear under the compositor"`
- **THEN** the note is among the results

#### Scenario: Jargon the model does not know
- **WHEN** an agent runs `zettel find picom`
- **THEN** notes containing `picom` rank first

#### Scenario: Punctuation in the query
- **WHEN** an agent runs `zettel find 'class_g: NOT (fix'`
- **THEN** the command does not fail on syntax and ranks by the words

#### Scenario: Quotes lost by the shell
- **WHEN** the shell passes `'"class_g"'` to `zettel find` as `class_g`
- **THEN** the `query:` line shows `class_g` as ranked, not exact

#### Scenario: Words as separate arguments
- **WHEN** an agent runs `zettel find menus picom`
- **THEN** the results are the same as for `zettel find "menus picom"`

#### Scenario: Title outranks body
- **WHEN** one note has `picom` in its title and another only in its body
- **THEN** the first is listed first

### Requirement: Search results
Without a query, `zettel find` SHALL list every matching note, newest first. A query of only quoted phrases SHALL list every note containing them, ranked by BM25. Any other query SHALL list the best 20. A query that is a note ID SHALL list that note first, then the notes most similar to it, and SHALL fail when no note has that ID.

#### Scenario: Exact phrase
- **WHEN** 30 notes contain `class_g`, one only in a fenced code block, and an agent runs `zettel find '"class_g"'`
- **THEN** all 30 are listed

#### Scenario: Fuzzy query
- **WHEN** an agent runs `zettel find "menus vanish"` in an archive of 500 notes
- **THEN** the 20 best are listed, best first

#### Scenario: Notes like a given note
- **WHEN** an agent runs `zettel find --all 20261203T155100123Z`
- **THEN** that note is listed first, then notes from every scope ranked by similarity to it

#### Scenario: Unknown ID
- **WHEN** an agent runs `zettel find 20991231T000000000Z` and no note has that ID
- **THEN** the command exits nonzero and says no note has it

### Requirement: Help
`zettel --help` and `zettel <command> --help` SHALL print the usage, and the tag set with its meanings, and exit zero.

#### Scenario: Agent unsure of the tags
- **WHEN** an agent runs `zettel new --help`
- **THEN** it sees the flags of `new` and each value of the tag set with its one-line meaning

## MODIFIED Requirements

### Requirement: Note creation
`zettel new` SHALL read a UTF-8 Markdown body from stdin, or from `--file <path>`, write a note in the resolved scope under an ID unused in every scope, print its absolute path, the scope and why it was chosen, and sync. It SHALL fail only for a missing, empty or multi-line title or description, an empty body, a missing `--tag` or one outside the tag set, a `--meta` without `=` or whose value is not one line of YAML, or a `--project` naming no scope. Lint findings MUST NOT fail it.

#### Scenario: Note written
- **WHEN** an agent runs the command with a one-line title, description and tag, and a body
- **THEN** the file holds front matter with them, then the body, and the command prints its path and its scope with the matching entry or path

#### Scenario: Simultaneous writers
- **WHEN** two agents on one machine pick the same timestamp
- **THEN** the second uses the next free millisecond and both notes exist

#### Scenario: Evening in a timezone behind UTC
- **WHEN** a note is created at 22:00 on December 3 at UTC-3
- **THEN** it is stored under `2026/12/04`

### Requirement: Local-time queries
`zettel find` SHALL read `--date` as a local day, month or year, or an inclusive range of them with either end open, and match every date without it. It SHALL print the archive folder once, then each matching zettel's path from the archive root, local time and title, with its description below, from the resolved scope, or from every scope with `--all` or, saying so, when the directory resolves to no project.

#### Scenario: Open range
- **WHEN** an agent runs `zettel find --date 2026-11..`
- **THEN** every note from November 1, local time, onwards is listed

#### Scenario: Local day spans two UTC days
- **WHEN** a user at UTC-3 runs `zettel find --date 2026-12-03`
- **THEN** the result includes the note stored under `2026/12/04` at 01:00 UTC and excludes notes before 03:00 UTC on December 3

#### Scenario: Outside any project
- **WHEN** an agent runs `zettel find` in a folder that is in no repository or project
- **THEN** every scope is searched and the output says so

### Requirement: Credential redaction
`zettel new` and `zettel sync` SHALL replace recognizable credentials, such as private key blocks and known token formats, in the notes they write or that changed, and SHALL warn when they do.

#### Scenario: Ordinary prose
- **WHEN** a body contains `token: expired`
- **THEN** the text is unchanged

#### Scenario: Hand-edited note
- **WHEN** an agent pastes a private key into a note and runs `zettel sync`
- **THEN** the key is replaced before the commit and a warning is printed

### Requirement: Locating notes
`zettel where` SHALL print the archive folder; the resolved scope, its folder and why it was chosen; its repositories and local paths; its latest monthly summary; the path, title and description of its five latest notes; the tag set with its meanings; up to 30 of its most used hashtags and `metadata` keys; any lint rules; and, when resolution fell through to the inbox, the suggestions.

#### Scenario: Agent searches the archive
- **WHEN** an agent runs `zettel where` in a mapped repository
- **THEN** it gets the archive folder, the project's folder, its latest summary and recent notes, which it can read with ordinary tools

#### Scenario: Names already in use
- **WHEN** the project's notes use `#steam` 40 times and `#ssh` twice, and the `metadata` key `ticket` once
- **THEN** `where` lists `steam` before `ssh` and lists `ticket`, and suggests no other names

### Requirement: Corrections
The CLI SHALL accept direct edits to, hand-written notes in, and moves of notes between, any scopes as normal changes; editing a file and running `zettel sync` is how an agent adds to or corrects a note.

#### Scenario: Old note corrected
- **WHEN** a summarized note is edited and `zettel sync` runs
- **THEN** the edit is committed and its daily summary is due again

### Requirement: Offline check
`zettel check` SHALL report, over every scope and without changing the archive's files or using the network: notes whose name, folder or front matter is wrong, including top-level keys outside the allowed ones, zettels without front matter tags and values outside the tag set; lint findings; missing or stale summaries; invalid or reserved folder names; invalid project config or `zettel.toml`; and missing `.gitattributes` or `.gitignore` lines. It SHALL exit nonzero when it finds any.

#### Scenario: Problem found
- **WHEN** a note has no description
- **THEN** the command names the file and exits nonzero

#### Scenario: Note in the wrong day
- **WHEN** a note's ID is 01:00 UTC on December 4 and it is in `2026/12/03/`
- **THEN** the command names the file

## REMOVED Requirements

### Requirement: Append only to unsummarized notes
**Reason**: Summaries hash their children, so an edited note makes its summaries due again; the guard only forced extra notes.
**Migration**: Edit the note file, then run `zettel sync`.
