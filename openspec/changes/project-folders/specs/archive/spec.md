## ADDED Requirements

### Requirement: Note format
A note SHALL be `zettels/<yyyy>/<mm>/<dd>/<id>.md` in a scope, its ID its UTC time to the millisecond as `yyyymmddThhmmssSSSZ`, and SHALL start with YAML front matter whose top-level keys are only `title`, `description`, `labels`, `reference`, `tags` and `metadata`, in that order, then a blank line and the body, with no project key or file paths. `zettel sync` SHALL move other top-level keys of a changed note into `metadata` and warn, leaving a key whose name `metadata` already has.

#### Scenario: Old header form
- **WHEN** a changed note starts with `summary: <text>` and a `---` line and its body ends with `#decision`
- **THEN** `zettel sync` rewrites it into front matter with that text as `description`, `labels` holding `decision`, and the rest of the body, and warns that it has no `title`

#### Scenario: Editor key moved
- **WHEN** a changed note has a top-level `aliases: [ssh fix]`
- **THEN** `zettel sync` moves it to `metadata` as `aliases: [ssh fix]` and warns

#### Scenario: Name already in metadata
- **WHEN** a changed note has a top-level `aliases` and its `metadata` already has `aliases`
- **THEN** `zettel sync` leaves both, warns, and `zettel check` reports the top-level key

### Requirement: Title and description
Zettels and summaries SHALL have a one-line `title`, a short statement of the note's point, and a one-line `description` that summarizes the note, both written as YAML strings and quoted when YAML would misread them. `zettel new` and `zettel summarize --write` SHALL take them from `--title` and `--description`. `new`, `--write` and `sync` SHALL warn, and still write, when a title is over 80 characters or a description over 200. `check` SHALL report a missing one.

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
The Markdown of notes, topics and summaries, including hashtags and wikilinks, the names in `tags`, and everything in `metadata` SHALL be user-built. The CLI MUST NOT change them, except to redact credentials and convert the v0.3 form, MUST NOT suggest tags, link targets or metadata keys, and SHALL report nothing about them beyond their syntax unless a lint rule in `zettel.toml` asks.

#### Scenario: Hard line break kept
- **WHEN** a changed note has a line ending in two spaces
- **THEN** `zettel sync` keeps both spaces

#### Scenario: Ambiguous link left alone
- **WHEN** a note in `desktop` links to `[[2026-12-03]]`, that day has summaries in `desktop` and `inbox`, and `zettel.toml` has no `links` rule
- **THEN** `zettel sync` leaves the link unchanged and reports nothing

### Requirement: Labels
Labels SHALL be typed: front matter `labels` holds values from the fixed set `decision`, `discovery`, `problem`, `question`, `idea`, `reference`, `correction` and `checkpoint`, the same for every note type and not configurable. Every zettel SHALL have at least one. `zettel new` SHALL require `--label` and reject values outside the set; `sync` SHALL warn and `check` SHALL report a zettel without labels or with others. Hashtags MUST NOT be read as labels, nor labels as tags.

#### Scenario: Labelled note
- **WHEN** an agent runs `zettel new` with `--label problem --label decision`
- **THEN** the front matter holds `labels: [decision, problem]`

#### Scenario: Label outside the set
- **WHEN** an agent runs `zettel new` with `--label decisions`
- **THEN** no note is written, the command exits nonzero and lists the set

#### Scenario: No label
- **WHEN** an agent runs `zettel new` without `--label`
- **THEN** no note is written, the command exits nonzero and lists the set

#### Scenario: Hand-written zettel without labels
- **WHEN** a changed zettel has no `labels`
- **THEN** `zettel sync` commits it and warns, and `zettel check` reports it

#### Scenario: Hashtag with a label's name
- **WHEN** a note has `labels: [idea]` and its body contains `#decision`
- **THEN** `zettel find --label decision` does not list it and `zettel find --tag decision` does

#### Scenario: Labels on a topic
- **WHEN** a topic file has `labels: [reference]` in its front matter
- **THEN** the CLI reads it and reports nothing

#### Scenario: Topic label outside the set
- **WHEN** a topic file has `labels: [draft]`
- **THEN** `zettel check` reports `draft` and lists the set

### Requirement: Label format
The CLI SHALL write `labels` and `tags` on one line as YAML flow arrays, `[a, b]`, with labels in the set's order and each once. It SHALL also read a comma-separated string, a single value and a block list, and `zettel sync` SHALL rewrite them in changed notes into that form. `zettel check` SHALL report either key when it is a mapping or holds items that are not plain strings.

#### Scenario: Comma-separated labels
- **WHEN** a changed note has `labels: decision, problem`
- **THEN** `zettel find --label problem` lists it and `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Block list from Obsidian
- **WHEN** a changed note has `labels` as a block list of `decision` and `idea`
- **THEN** both labels are read and `zettel sync` rewrites the value to `[decision, idea]`

#### Scenario: Labels out of order
- **WHEN** a changed note has `labels: [problem, decision, problem]`
- **THEN** `zettel sync` rewrites the value to `[decision, problem]`

#### Scenario: Labels that are not strings
- **WHEN** a note has `labels: {kind: decision}`
- **THEN** `zettel check` reports that `labels` must be a list of labels

### Requirement: Reference key
`zettel new` SHALL add `reference` when the current directory is in a Git repository with a remote, in every scope: the normalized remote that matched a project, else `origin`, else the first remote, then `@` and the current branch. It SHALL leave out `@<branch>` on a detached HEAD, and the key outside such a repository. A reference SHALL have the form of a project entry without patterns, split into repository and branch at its first `@`.

#### Scenario: Note from a worktree
- **WHEN** an agent creates a note in a worktree of `github.com/kxress/dotfiles` on branch `steam-theme`
- **THEN** the front matter holds `reference: github.com/kxress/dotfiles@steam-theme`

#### Scenario: Detached HEAD
- **WHEN** an agent creates a note in a checkout of `github.com/kxress/dotfiles` with a detached HEAD
- **THEN** the front matter holds `reference: github.com/kxress/dotfiles`

#### Scenario: Branch with a slash
- **WHEN** an agent creates a note on branch `feature/icons` of `github.com/kxress/x`
- **THEN** the front matter holds `reference: github.com/kxress/x@feature/icons`, which the entry `github.com/kxress/x@feature/*` matches

#### Scenario: Folder without Git
- **WHEN** an agent creates a note with `--label idea` in a folder that is not in a repository
- **THEN** the front matter holds only `title`, `description` and `labels`

### Requirement: Custom metadata
Any note type MAY carry `metadata`, a user-built YAML mapping with any keys, values and nesting. `zettel new --meta <key>=<value>` SHALL set keys, nesting at `.` and parsing the value as one line of YAML. Otherwise the CLI MUST NOT add, remove or change anything in it, except to redact credentials and move stray top-level keys in, and SHALL keep it when rewriting front matter. `zettel check` SHALL report a `metadata` that is not a mapping.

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
- **WHEN** a summary carries `metadata` and an agent saves a new version with `zettel summarize --write`
- **THEN** the new file keeps that `metadata`

### Requirement: Markdown parsing
The CLI SHALL read front matter, links and tags with a CommonMark parser and MUST NOT find links or tags in fenced, indented or inline code or in HTML, as Obsidian and Foam do not.

#### Scenario: Tag in a code block
- **WHEN** a note has `#idea` only inside a fenced code block
- **THEN** no tag is found

#### Scenario: Link in inline code
- **WHEN** a note has `` `[[missing]]` ``
- **THEN** no link is found and nothing is reported

### Requirement: Tags
A tag SHALL follow Obsidian's syntax, which Foam also reads: `#` and a name of letters, digits, emoji, `_`, `-` and `/`, with a non-digit, no spaces, `/` for nesting, compared without case. Front matter `tags` SHALL hold names without `#`. Tags are user-built: any tag SHALL be accepted without a warning unless a lint rule restricts tags.

#### Scenario: Free tag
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

#### Scenario: Foam tag string
- **WHEN** a changed note has `tags: idea, reference` in its front matter
- **THEN** both tags are found and `zettel sync` rewrites the value to `[idea, reference]`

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

#### Scenario: Block link and embed
- **WHEN** a note has `![[20261203T155100123Z#^fix]]` and that note has a line ending in `^fix`
- **THEN** the link resolves

### Requirement: Portable links
Links the CLI writes SHALL be a bare name when it is unique in the archive, otherwise the full path from the archive root without a leading `/` or `.md`, which Obsidian and Foam resolve alike. The CLI MUST NOT rewrite links in a body.

#### Scenario: Month lists its days by path
- **WHEN** an agent saves the `desktop/2026-12` summary and `2026-12-03` also has an `inbox` summary
- **THEN** the summary links that day as `[[desktop/summaries/daily/2026/12/2026-12-03]]`

### Requirement: Lint rules
An optional synced `zettel.toml` at the archive root MAY hold a `[lint]` table with `tags`, the allowed tags, each also allowing the tags nested under it, compared without case; `metadata`, the allowed top-level `metadata` keys; and `links = true`. A missing rule SHALL leave that content free. `new` and `sync` SHALL warn about findings and still save; `check` SHALL report them. Any other key, including one for a strict field, SHALL make the file invalid.

#### Scenario: Tag outside the set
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
- **WHEN** `zettel.toml` has `labels = ["draft"]` under `[lint]`
- **THEN** `zettel check` reports the file as invalid, and the label set is unchanged

### Requirement: Search
`zettel find` SHALL accept, combined with dates and scope: `--label` and `--tag`, repeatable with all required, tags ignoring case and including nested ones; `--meta <key>[=<value>]`, repeatable, matching a `metadata` key, nested at `.`, whose value or one of its list items equals the value; `--links-to <target>`, resolved like a link; and `--reference <entry>`, matching a note's `reference` like a project entry.

#### Scenario: Backlinks across projects
- **WHEN** an agent runs `zettel find --all --links-to 20261203T155100123Z`
- **THEN** every note in any scope that links to that ID is listed

#### Scenario: Notes from one repository
- **WHEN** an agent runs `zettel find --all --reference github.com/kxress/dotfiles`
- **THEN** notes from every branch of that repository are listed from every scope

#### Scenario: Notes from some branches
- **WHEN** an agent runs `zettel find --all --reference github.com/kxress/dotfiles@steam-*`
- **THEN** only notes whose `reference` has a branch matching `steam-*` are listed

### Requirement: Search query
`zettel find <query>` SHALL search titles, descriptions and bodies, code included. Each quoted phrase MUST appear. The other words SHALL rank notes by fusing, by reciprocal rank, BM25 with English stemming and the title weighted over the description over the body, and the cosine similarity of the notes' embeddings to the query's. Punctuation MUST NOT be read as syntax. Each result SHALL show a snippet of the match when there is one.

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

#### Scenario: Title outranks body
- **WHEN** one note has `picom` in its title and another only in its body
- **THEN** the first is listed first

### Requirement: Search results
Without a query, `zettel find` SHALL list every matching note in time order. A query of only quoted phrases SHALL list every note containing them, ranked by BM25. Any other query SHALL list the best 20. A query that is a note ID SHALL rank notes by similarity to that note and leave it out, and SHALL fail when no note has that ID.

#### Scenario: Exact phrase
- **WHEN** 30 notes contain `class_g`, one only in a fenced code block, and an agent runs `zettel find '"class_g"'`
- **THEN** all 30 are listed

#### Scenario: Fuzzy query
- **WHEN** an agent runs `zettel find "menus vanish"` in an archive of 500 notes
- **THEN** the 20 best are listed, best first

#### Scenario: Notes like a given note
- **WHEN** an agent runs `zettel find --all 20261203T155100123Z`
- **THEN** notes from every scope are ranked by similarity to that note, which is not listed

#### Scenario: Unknown ID
- **WHEN** an agent runs `zettel find 20991231T000000000Z` and no note has that ID
- **THEN** the command exits nonzero and says no note has it

### Requirement: Similar notes
`zettel new` SHALL warn with the path of a note in the same scope from the same local day whose title and description share at least 60% of their words with the new one's, and SHALL still write the new note.

#### Scenario: Agent records the same fix twice
- **WHEN** an agent creates a note whose title and description nearly repeat one written an hour earlier in the same project
- **THEN** both notes exist and the warning gives the earlier note's path

## MODIFIED Requirements

### Requirement: Note creation
`zettel new` SHALL read a UTF-8 Markdown body from stdin, or from `--file <path>`, write a note in the resolved scope under an ID unused in every scope, print its path, the scope and why it was chosen, and sync. It SHALL fail only for a missing, empty or multi-line title or description, an empty body, a missing `--label` or one outside the set, a `--meta` without `=` or whose value is not one line of YAML, or an invalid project name. Lint findings MUST NOT fail it.

#### Scenario: Note written
- **WHEN** an agent runs the command with a one-line title, description and label, and a body
- **THEN** the file holds front matter with them, then the body, and the command prints its path and its scope with the matching entry or path

#### Scenario: Simultaneous writers
- **WHEN** two agents on one machine pick the same timestamp
- **THEN** the second uses the next free millisecond and both notes exist

#### Scenario: Evening in a timezone behind UTC
- **WHEN** a note is created at 22:00 on December 3 at UTC-3
- **THEN** it is stored under `2026/12/04`

### Requirement: Local-time queries
`zettel find` SHALL interpret `--from` and `--to` as inclusive local dates, and print each matching note's ID, local time, scope and title, with its description below, from the resolved scope or, with `--all`, from every scope. Without dates it SHALL match every date.

#### Scenario: Local day spans two UTC days
- **WHEN** a user at UTC-3 finds notes for December 3
- **THEN** the result includes the note stored under `2026/12/04` at 01:00 UTC and excludes notes before 03:00 UTC on December 3

### Requirement: Credential redaction
`zettel new` and `zettel sync` SHALL replace recognizable credentials, such as private key blocks and known token formats, in the notes they write or that changed, and SHALL warn when they do.

#### Scenario: Ordinary prose
- **WHEN** a body contains `token: expired`
- **THEN** the text is unchanged

#### Scenario: Hand-edited note
- **WHEN** an agent pastes a private key into a note and runs `zettel sync`
- **THEN** the key is replaced before the commit and a warning is printed

### Requirement: Locating notes
`zettel where` SHALL print the archive folder; the resolved scope, its folder and why it was chosen; the project's repositories and local paths; the path of its latest monthly summary; the ID, title and description of its five latest notes; the label set and any lint rules; and, in the inbox from outside the archive, the suggestions for the current repository.

#### Scenario: Agent searches the archive
- **WHEN** an agent runs `zettel where` in a mapped repository
- **THEN** it gets the archive folder, the project's folder, its latest summary and recent notes, which it can read with ordinary tools

### Requirement: Corrections
The CLI SHALL accept direct edits to, hand-written notes in, and moves of notes between, any scopes as normal changes; editing a file and running `zettel sync` is how an agent adds to or corrects a note.

#### Scenario: Old note corrected
- **WHEN** a summarized note is edited and `zettel sync` runs
- **THEN** the edit is committed and its daily summary is due again

### Requirement: Offline check
`zettel check` SHALL report, over every scope and without changing the archive's files or using the network: notes whose name, folder or front matter is wrong, including stray keys, zettels without labels and values outside the label set; lint findings; missing or stale summaries; invalid or reserved folder names; invalid project config or `zettel.toml`; and missing `.gitattributes` or `.gitignore` lines. It SHALL exit nonzero when it finds any.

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
