## Why

The archive should be one repository whose top-level folders are projects and an inbox, matched to Git repositories, branches and worktrees on any machine. The CLI should keep only what agents get wrong (UTC IDs, project lookup, hashes, Git merging), do everything else implicitly, and tell the agent where a note went and what to do next, so agents think less.

## What Changes

- **BREAKING** Project archives inside repositories are removed, with mirroring, `--user` and `init --project`.
- **BREAKING** Every top-level folder of the archive is a project, except `inbox/`, which holds notes that belong to no project yet. The root holds no notes, summaries or topics. A project has a synced `project.toml` listing repositories, with patterns and optional branches, and a gitignored `project.local.toml` listing this machine's folders.
- Ownership: the Markdown (hashtags and wikilinks included) and `metadata` are 100% user-built; everything else is 100% strict and opinionated, with no settings. The CLI never suggests hashtags, links or metadata keys, never changes them except to redact credentials and set link titles, and judges them only by lint rules the user writes.
- **BREAKING** Notes use YAML front matter with a fixed key set in a fixed order: `title`, `description`, `tags`, `repo` (`<repository>@<branch>`, the form of a project entry) and `metadata`. There is no project key; the folder is the project. Obsidian's `aliases` and `cssclasses` and keys the user lists in `zettel.toml` are kept; other keys are reported, never moved.
- **BREAKING** The v0.3 one-line summary becomes two required one-line fields set by `new --title` and `--description`: `title`, a short statement of the note's point in the style of Andy Matuschak's note titles, which Foam and publishers show as the note's name; and `description`, the note's summary. Converted v0.3 notes keep their summary as `description` and their body unchanged, and get titles written once at release.
- Notes may carry `metadata`, a free YAML mapping. `new --meta <key>=<value>` sets it and `find --meta` searches it.
- **BREAKING** The CLI becomes `new`, `find`, `where`, `file`, `sync`, `check`, `summarize`, `--help` and `--version`. Removed: `init`, `list`, `path`, `append`, `version`, `--at`, `--no-sync`, `--dry-run`.
- The project comes from the current directory: repository and branch, then folder. `--project` names an existing project. Notes from unknown repositories go to the inbox with ranked suggestions, and `zettel file`, run once the user agrees, maps a repository, branch pattern or folder to a project, creating it, and moves its inbox notes. `zettel file inbox` keeps a repository unfiled without further suggestions.
- Links and tags follow Obsidian's and Foam's syntax: wikilinks with headings, blocks, display text, embeds and paths; nested, case-insensitive hashtags; front matter `tags`, which both editors list with the hashtags. They are parsed with a CommonMark parser, so code is never read as links or tags. Links the CLI writes resolve the same way in both editors; link targets in bodies are never changed.
- Link titles: the text of a wikilink to a zettel is always that zettel's title. Agents link by bare ID, and `sync` turns `[[20261203T155100123Z]]` into `[[20261203T155100123Z|picom blur hides Steam's popup menus]]` in every note, summary and topic, and updates those links when a title changes, so IDs read as titles in both editors. Other text on such links is replaced, and in table cells the separator is written `\|` so the cell stays whole; embeds and links to summaries, topics and other files keep their text.
- **BREAKING** Front matter `tags` is typed: written on one line in the set's order (`tags: [decision, problem]`), with values from a fixed tag set (`decision`, `discovery`, `problem`, `question`, `idea`, `reference`, `progress`), each with a one-line meaning the CLI prints. These were v0.3's label hashtags; `correction` is dropped, because a note is corrected by editing it, and `checkpoint` becomes `progress`. The set cannot be extended. Every zettel needs at least one, and `new` requires `--tag`. Hashtags in the body become free subject tags, and `find --tag` searches both, as Obsidian and Foam do.
- An optional `zettel.toml` at the archive root lists extra front matter keys to keep and lets the user lint user-built content: allowed hashtags, allowed `metadata` keys, and link checks. Without it nothing user-built is checked; findings warn and never stop a write.
- The CLI never blocks on archive state: it creates the folder, runs `git init`, writes `.gitattributes` and `.gitignore`, commits, pushes when there is a remote, and warns instead of failing.
- `sync` tidies the strict parts of changed notes (front matter, line endings, credential redaction; never the body, apart from link titles), sets link titles across the archive, warns about missing front matter tags or values outside the set, unknown keys, lint findings and misplaced files, and files inbox notes whose repository now has a project. It does the same for whatever a merge brings before pushing, and topics merge like notes. `check` runs the checks over the whole archive.
- `find` searches by local date, tag, metadata, backlink and repository, and by a query, `find <query>`. The query ranks notes by their words, using SQLite FTS5 with BM25 and English stemming, and by meaning, using a small static embedding model built into the CLI with no service or download. Quoted phrases make it exact, and `find` prints how it read the query. A note ID as the query gives notes like it. Results are zettels, as paths from the archive root; outside any project, `find` searches every scope and says so. `where` gives an agent its project, repositories, latest summary, recent notes, the tag set and the hashtags and keys already in use in one call. Reads fetch at most once a minute.
- A local SQLite index in `.git/zettel/` makes every query fast. The Markdown files stay the only source of truth: the index holds only data derived from them, is never committed, is rebuilt when missing, stale or from another version, and deleting it changes nothing but speed.
- Summaries stay daily, monthly and yearly, per project and for the inbox, written by the summarizer command as in v0.3.1 (`ZETTEL_SUMMARIZER`, default `claude -p` with Haiku). Its built-in prompt now asks for the title and description as well as the body.
- Skills: `zettel-write` and `zettel-search` replace `zettel-capture` and `zettel-recall`, with one guide for tags, hashtags, wikilinks and metadata. `zettel-migrate` is removed; migrating the user's existing vaults is a documented plan.

## Capabilities

### New Capabilities
- `index`: the disposable SQLite index, its freshness and rebuilds, and embeddings.
- `project-folders`: project folders and their config, how a directory resolves to a project, suggestions for unknown repositories, `zettel file` and inbox filing.

### Modified Capabilities
- `archive`: note format with typed `tags`, `repo` and `metadata`, kept editor keys, user-built content and lint rules, Markdown parsing, Obsidian- and Foam-compatible tags and links, portable links, link titles, `new` output, `find` with text and meaning search, `where`, `--help`, `check`; `append` removed.
- `sync`: implicit Git setup, never blocking, tidying changed and merged notes, reads sync first with throttled fetches, union merge of notes, topics and project config.
- `summaries`: per project and inbox; the summarizer writes title, description and body; child lists with note titles.
- `agent-plugin`: renamed skills, the tags, hashtags, links and metadata guide, project behaviour, no migrate skill.
- `migration`: removed.
- `project-archive`: removed.

## Impact

- CLI: most of `main.go`, `project.go` and the summary prompt and parsing are replaced; the summarizer runner stays. The first outside dependencies are `github.com/BurntSushi/toml`, goldmark with its table extension and the `go.abhg.dev/goldmark` wikilink and hashtag extensions, and a pure-Go SQLite driver. The blink-8M Model2Vec model (MIT, about 8 MB as int8) is built into the binary.
- Skills, generated plugin and Codex skills, README, release 0.4.0, a vault migration document.
- The user's archive moves its root notes and summaries into `inbox/` once, at release.
