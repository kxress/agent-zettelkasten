## 1. Remove

- [ ] 1.1 Delete `project.go`, `project_test.go`, mirroring, `--user`, `archive.project` and the two-archive lock order
- [ ] 1.2 Remove `init`, `list`, `path`, `append`, the `version` command, `--at`, `--no-sync` and `--dry-run`; add `--version`
- [ ] 1.3 Remove the summarizer: `summarizer()`, `splitCommand`, `ZETTEL_SUMMARIZER`, the model timeout and their tests

## 2. Archive and note format

- [ ] 2.1 Add a `scope` type (inbox or project) found from the top-level folders; reserved and invalid names; make note, summary, link, check and search code take a scope
- [ ] 2.2 Front matter notes and summaries: read both forms; closed key set `title`, `description`, `labels`, `reference`, `tags`, `metadata` in that order; stray top-level keys moved into `metadata` unless the name is taken
- [ ] 2.3 `reference` key (`<repository>@<branch>`) from the current repository in `new`; parsing it at the first `@`
- [ ] 2.4 `metadata`: a free mapping kept untouched by tidy and `summarize --write`, redaction and stray-key moves only, `check` for non-mappings; `new --meta <k>=<v>` with `.` nesting and one-line YAML values; `find --meta <k>[=<v>]` matching values and list items
- [ ] 2.5 Parse with goldmark and the `go.abhg.dev/goldmark` wikilink, hashtag (Obsidian variant) and frontmatter extensions; edit front matter as a YAML node tree; quote `title` and `description` when needed
- [ ] 2.6 Labels: a typed enumeration in a fixed order, the same set for every note type and not extendable; at least one required on zettels (`new` fails, `sync` warns, `check` reports); written as a one-line YAML flow array in the set's order without repeats, read also from comma-separated strings, single values and block lists; conversion of v0.3 vocabulary hashtags; kept apart from tags
- [ ] 2.7 Tags: Obsidian syntax, nesting, case-insensitive matching, front matter `tags` written on one line and read from lists and Foam strings; user-built, no suggestions or reports without a lint rule
- [ ] 2.8 Links: all forms, resolution by root path, relative path, unique suffix and folder index; broken, ambiguous, heading and block checks only under the `links` lint rule
- [ ] 2.9 Portable links in everything the CLI writes; no rewriting of links in bodies
- [ ] 2.10 Compatibility fixture vault covering the cases in Obsidian's and Foam's docs: `#1984`, `#y1984`, nested tags, one-line `labels` shown as a list property and not as tags, nested `metadata`, code, URLs, `[[x#Heading#Sub]]`, `[[x#^block]]`, `![[x]]`, `[[/x]]`, `[[../x]]`, suffixes, folder index, ambiguous names
- [ ] 2.11 IDs unique across scopes in `new`
- [ ] 2.12 `title` and `description`: required one-line strings on zettels and summaries, length warnings over 80 and 200 characters, v0.3 summary converted to `description`, `check` for missing ones
- [ ] 2.13 Lint: load `zettel.toml` `[lint]` with `tags` (nested allowed, case-insensitive), `metadata` and `links`; invalid for unknown keys and strict fields; findings as warnings in `new`/`sync`, reports in `check`, rules printed by `where`
- [ ] 2.14 Tests: user-built content untouched by tidy (hard line breaks, links, `metadata` order), no reports without `zettel.toml`, each lint rule, a `labels` lint rule rejected

## 3. Index and search

- [ ] 3.1 Spike: a pure-Go SQLite driver with FTS5 and JSON functions (`modernc.org/sqlite` or `github.com/ncruces/go-sqlite3`), and blink-8M against potion-base-8M on 20 real queries over the user's archive; measure on kdsk0-win11 and klap0-devuan and record the choices in design.md
- [ ] 3.2 `index.db` in `.git/zettel/`: files, labels, tags, `metadata` as JSON, links, headings and blocks, path suffixes, FTS5; `user_version`; WAL, busy timeout and `BEGIN IMMEDIATE` updates
- [ ] 3.3 Freshness: stat walk, parsing new and changed files, 2-second recheck by content hash, deletions; rebuild when missing, corrupt or from another version; in-memory fallback with one warning
- [ ] 3.4 Answer every query from the index: `find`, `where`, backlinks, link checks, lint, suggestions, filing, similar notes, summary hashes, ID uniqueness
- [ ] 3.5 `find <query>`: words as quoted FTS5 terms, required phrases, `porter` over `unicode61` without diacritics, BM25 weights, snippets; phrase-only queries list every match, others the best 20
- [ ] 3.6 Embeddings: a converter pinned to a model revision and checksum writes the int8 model and vocabulary, committed with the MIT notice and built in with `go:embed`; BERT pre-tokenizer and WordPiece, mean pooling and normalization, matching Model2Vec's vectors on golden texts; vectors in `index.db`; cosine ranking fused with BM25 by reciprocal rank; a note ID as the query
- [ ] 3.7 Tests: every query gives the same results with the index deleted, unwritable, corrupt or from an older schema; edits, deletions and merges outside the CLI; same-second edit; parallel commands; queries with punctuation; embeddings on an offline machine; a model change
- [ ] 3.8 Benchmark on a generated 10,000-note archive: cold build with embeddings, warm `find` with and without a query, `where` and `check`

## 4. Projects

- [ ] 4.1 Add `github.com/BurntSushi/toml`; load and merge `project.toml` and `project.local.toml`, ignoring duplicates; write entries one per line, sorted
- [ ] 4.2 Remote normalization, `@<branch>` entries and matching references against entries, with table tests
- [ ] 4.3 Repository facts from one `git rev-parse` and one `git config` call; main location for normal and bare repositories
- [ ] 4.4 Resolution order: `--project`, archive folders, branch entry, exact entry, pattern, deepest path, inbox; ambiguity warning; platform path comparison
- [ ] 4.5 Creating projects by name, with the similar-name warning
- [ ] 4.6 Suggestions: notes from the same repository, sibling `.git/config` files, owner and name words; suggested name for a new project
- [ ] 4.7 Tests: main checkout, worktree elsewhere, bare repository with a worktree, branch entry over repository entry, pattern for a new clone, two projects claiming a remote, nested paths, inside the archive, sibling suggestion

## 5. Sync

- [ ] 5.1 Implicit setup: folder, `git init -b master`, `.gitattributes` and `.gitignore` lines, creation message
- [ ] 5.2 Never block: no remote, unreachable remote, conflicts and ambiguous projects warn and exit zero
- [ ] 5.3 Tidy only the strict parts of changed notes and summaries: front matter order and forms, stray-key moves, LF, final newline, redaction; bodies untouched; warn on missing or unknown labels, lint findings and placement
- [ ] 5.4 File inbox notes whose `reference` resolves to a project; notice for repositories with three or more inbox notes
- [ ] 5.5 Union merge of `project.toml`; upstream side for summary conflicts in every scope
- [ ] 5.6 Tests: fresh folder, no remote, hand-written CRLF note, old header conversion, pasted key redacted, project summary conflict, two machines adding entries, mapping from another machine filing inbox notes

## 6. Commands

- [ ] 6.1 `new` with required `--title`, `--description` and `--label`, `--meta`, `--project`, scope and reason output, suggestions, similar-note and lint warnings, and implicit sync
- [ ] 6.2 `find [<query>]` printing titles with descriptions below and snippets for a query, with dates, `--label`, `--tag`, `--meta`, `--links-to`, `--reference`, `--project` and `--all`, syncing first
- [ ] 6.3 `where` overview with the label set and lint rules, syncing first
- [ ] 6.4 `file <project> [<reference>|<path>] [--branch]`: entries, moving entries between projects, moving inbox notes, sync
- [ ] 6.5 `check` over every scope: placement, front matter and stray keys, labels, lint findings, summaries, folder names, project config, `zettel.toml`, Git settings files
- [ ] 6.6 `summarize`: delete empty-period summaries, print ready summaries with inputs and the save command, list waiting ones; `--write <scope>/<key> --title <t> --description <d>` with front matter, kept `metadata` and hashed references; inputs show each child's title and description
- [ ] 6.7 Tests for each command, including a summary cascade inside a project driven by `--write` and summaries going due when notes move between scopes

## 7. Skills and docs

- [ ] 7.1 `zettel-write` replacing `zettel-capture`: titles as short statements of the point with the weak and good examples, descriptions as the one-line summary; labels from the set on every note; hashtags, wikilinks and `--meta` encouraged with no names prescribed; lint rules from `where`
- [ ] 7.2 `zettel-search` replacing `zettel-recall`, with `find` queries
- [ ] 7.3 Remove `zettel-migrate`; regenerate the plugin and Codex skills
- [ ] 7.4 README: the ownership principle, layout, note format, labels, `reference`, `metadata`, tags and links, `zettel.toml` lint, the disposable index and search, opening the archive in Obsidian or Foam, projects and entries, resolution, filing, CLI, cloning on another machine
- [ ] 7.5 `docs/migrating-vaults.md` for the user's existing vaults

## 8. Release

- [ ] 8.1 Version 0.4.0 in the CLI and plugin; `mise run check` on kdsk0-win11 and klap0-devuan
- [ ] 8.2 Open the fixture vault in Obsidian and in Foam and confirm every link and tag resolves as `zettel check` says, that editing another property in Obsidian keeps nested `metadata`, and that Foam, and Obsidian with the Front Matter Title plugin, show titles
- [ ] 8.3 Tag v0.4.0; install the binary, plugin and Codex skills on both machines, removing the old skill names
- [ ] 8.4 Move the archive's root `zettels/` and `summaries/` into `inbox/` and sync; have an agent write a title for every note `check` lists
- [ ] 8.5 With the user, file agent-zettelkasten, steam-twill, dotfiles and qhostty-deb into projects and move their existing notes
- [ ] 8.6 Choose with the user which vaults to migrate and into which scopes, then migrate them with the document
