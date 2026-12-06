## 1. Remove

- [ ] 1.1 Delete `project.go`, `project_test.go`, mirroring, `--user`, `archive.project` and the two-archive lock order
- [ ] 1.2 Remove `init`, `list`, `path`, `append`, the `version` command, `--at`, `--no-sync` and `--dry-run`; add `--version` and `--help`, with the tag set's meanings in `--help`

## 2. Archive and note format

- [ ] 2.1 Add a `scope` type (inbox or project) found from the top-level folders; reserved and invalid names; make note, summary, link, check and search code take a scope
- [ ] 2.2 Front matter notes and summaries: read both forms; key set `title`, `description`, `tags`, `repo`, `metadata` in that order, then `aliases`, `cssclasses` and `zettel.toml` `keys` kept as written; other keys warned and reported, never moved; topics free
- [ ] 2.3 `repo` key (`<repository>@<branch>`) from the current repository in `new`, left out when the repository resolves to another scope; parsing it at the first `@`
- [ ] 2.4 `metadata`: a free mapping kept untouched by tidy and `summarize`, redaction only, `check` for non-mappings; `new --meta <k>=<v>` with `.` nesting and one-line YAML values; `find --meta <k>[=<v>]` matching values and list items
- [ ] 2.5 Parse with goldmark and the `go.abhg.dev/goldmark` wikilink, hashtag (Obsidian variant) and frontmatter extensions; edit front matter as a YAML node tree; quote `title` and `description` when needed
- [ ] 2.6 Front matter `tags`: a typed enumeration `decision discovery problem question idea reference progress` with built-in one-line meanings, not extendable; at least one required on zettels (`new --tag` fails listing the meanings and pointing subjects to hashtags, `sync` warns, `check` reports), none on summaries, free on topics; hashtags never count; written as a one-line YAML flow array in the set's order without repeats, other values kept after them, read also from comma-separated strings, single values and block lists; conversion of v0.3 vocabulary hashtags, `#checkpoint` to `progress`, `#correction` kept as a hashtag
- [ ] 2.7 Hashtags: Obsidian syntax, nesting, case-insensitive matching; user-built, no suggestions or reports without a lint rule; `find --tag` matching front matter tags and hashtags alike
- [ ] 2.8 Links: all forms, resolution by root path, relative path, unique suffix and folder index; broken, ambiguous, heading and block checks only under the `links` lint rule
- [ ] 2.9 Portable links in everything the CLI writes; link targets in bodies never changed
- [ ] 2.10 Compatibility fixture vault covering the cases in Obsidian's and Foam's docs: `#1984`, `#y1984`, nested tags, one-line front matter `tags` listed with the hashtags in both editors' tag panes, nested `metadata`, `aliases`, code, URLs, `[[x#Heading#Sub]]`, `[[x#^block]]`, `[[id|title]]`, `[[id#Heading|title > Heading]]`, `[[id\|title]]` in a table, `![[x]]`, `[[/x]]`, `[[../x]]`, suffixes, folder index, ambiguous names
- [ ] 2.11 IDs unique across scopes in `new`
- [ ] 2.12 `title` and `description`: required one-line strings on zettels and summaries, length warnings over 80 and 200 characters, v0.3 summary converted to `description`, `check` for missing ones
- [ ] 2.13 `zettel.toml`: `keys`, and `[lint]` with `tags` (hashtags only, the tag set always allowed, nested allowed, case-insensitive), `metadata` and `links`; invalid for unknown keys and strict fields; findings as warnings in `new`/`sync`, reports in `check`, rules printed by `where`
- [ ] 2.14 Tests: user-built content untouched by tidy (hard line breaks, links, `metadata` order, kept and unknown keys), no reports without `zettel.toml`, each lint rule, a strict-field lint rule rejected, a `tags` rule not extending the tag set
- [ ] 2.15 Link titles: set the text of every wikilink resolving to a zettel to its title (`<title> > <heading>` for heading links, title only for block links), replacing other text and dropping `[`, `]` and `|`; `\|` as the separator in table cells, read and written, repairing a bare `|`; skip embeds, links to summaries, topics and other files, missing IDs and zettels without a title; tests for a new note, a title edited by hand, a title arriving in a merge, custom text, a table cell, each skipped case, and the same output with the index deleted

## 3. Index and search

- [ ] 3.1 Spike: a pure-Go SQLite driver with FTS5 and JSON functions (`modernc.org/sqlite` or `github.com/ncruces/go-sqlite3`), and blink-8M against potion-base-8M on 20 real queries over the user's archive; measure on kdsk0-win11 and klap0-devuan and record the choices in design.md
- [ ] 3.2 `index.db` in `.git/zettel/`: files, tags marked as front matter or hashtag, `metadata` as JSON, links with their text and table flag, headings and blocks, path suffixes, FTS5; `user_version`; WAL, busy timeout and `BEGIN IMMEDIATE` updates
- [ ] 3.3 Freshness: stat walk, parsing new and changed files, 2-second recheck by content hash, deletions; rebuild when missing, corrupt or from another version; in-memory fallback with one warning
- [ ] 3.4 Answer every query from the index: `find`, `where` (including hashtags and `metadata` keys in use), backlinks, link checks, lint, suggestions, filing, summary hashes, ID uniqueness
- [ ] 3.5 `find <query>...`: words joined into one query, quoted FTS5 terms, required phrases, `porter` over `unicode61` without diacritics, BM25 weights, snippets, the `query:` line; phrase-only queries list every match, others the best 20
- [ ] 3.6 Embeddings: a converter pinned to a model revision and checksum writes the int8 model and vocabulary, committed with the MIT notice and built in with `go:embed`; BERT pre-tokenizer and WordPiece, mean pooling and normalization, matching Model2Vec's vectors on golden texts; vectors in `index.db`; cosine ranking fused with BM25 by reciprocal rank; a note ID as the query, listed first
- [ ] 3.7 Tests: every query gives the same results with the index deleted, unwritable, corrupt or from an older schema; edits, deletions and merges outside the CLI; same-second edit; parallel commands; queries with punctuation; quotes lost by the shell; embeddings on an offline machine; a model change
- [ ] 3.8 Benchmark on a generated 10,000-note archive: cold build with embeddings, warm `find` with and without a query, `where` and `check`

## 4. Projects

- [ ] 4.1 Add `github.com/BurntSushi/toml`; load `repos` from `project.toml` and `paths` from `project.local.toml`, in every scope including the inbox, ignoring duplicates; write entries one per line, sorted
- [ ] 4.2 Remote normalization, `@<branch>` entries and matching `repo` values against entries, with table tests
- [ ] 4.3 Repository facts from one `git rev-parse` and one `git config` call; main location for normal and bare repositories
- [ ] 4.4 Resolution order: `--project` naming an existing scope, archive folders, branch entry, exact entry, pattern, deepest path, inbox; inbox entries; ambiguity warning; platform path comparison
- [ ] 4.5 `--project` errors listing the closest names; project creation only in `zettel file`, with the similar-name warning
- [ ] 4.6 Suggestions at the last resolution step: notes with the same `repo`, sibling `.git/config` files, owner and name words; suggested name for a new project
- [ ] 4.7 Tests: main checkout, worktree elsewhere, bare repository with a worktree, branch entry over repository entry, pattern for a new clone, two projects claiming a remote, nested paths, inside the archive, sibling suggestion, repository kept in the inbox, unknown `--project`

## 5. Sync

- [ ] 5.1 Implicit setup: folder, `git init -b master`, `.gitattributes` and `.gitignore` lines, creation message
- [ ] 5.2 Never block: no remote, unreachable remote, conflicts and ambiguous projects warn and exit zero
- [ ] 5.3 Tidy only the strict parts of changed notes and summaries: front matter order and forms, LF, final newline, redaction; bodies, `metadata` and other keys untouched; warn on missing front matter tags or values outside the set, unknown keys, lint findings and placement; then link titles across the archive
- [ ] 5.4 File inbox notes whose `repo` resolves to a project
- [ ] 5.5 Union merge of `project.toml`; upstream side for summary conflicts in every scope
- [ ] 5.6 Reads fetch only when `.git/FETCH_HEAD` is over a minute old; writes always fetch
- [ ] 5.7 Tests: fresh folder, no remote, hand-written CRLF note, old header conversion, pasted key redacted, project summary conflict, two machines adding entries, mapping from another machine filing inbox notes, five reads in a minute

## 6. Commands

- [ ] 6.1 `new` with required `--title`, `--description` and `--tag`, `--meta`, `--project`, absolute path, scope and reason output, suggestions, lint warnings, summary notice and implicit sync
- [ ] 6.2 `find [<query>...]` printing the archive folder, then paths from the root with local time, title, description and snippets, newest first without a query; `--date` days, months, years and ranges, `--tag`, `--meta`, `--links-to`, `--repo`, `--project` and `--all`; syncing first
- [ ] 6.3 `where` overview with the tag set's meanings, hashtags and `metadata` keys in use and lint rules, syncing first
- [ ] 6.4 `file <scope> [<repo> | @<branch> | <path>]`: entries, branch patterns, `inbox`, moving entries between scopes, moving inbox notes, sync
- [ ] 6.5 `check` over every scope: placement, front matter and unknown keys, front matter tags, lint findings, summaries, folder names, project config, `zettel.toml`, Git settings files
- [ ] 6.6 `summarize`: keep the `ZETTEL_SUMMARIZER` runner; new prompt with each child's link, title, description and content, asking for front matter with `title` and `description` and a body; check the reply, record the hashes sent, keep `metadata`; child lists with note titles; write days, then months, then years; delete empty-period summaries; warn on failures and leave them due
- [ ] 6.7 Tests for each command, including a summary cascade inside a project with a fake summarizer, a reply without a title, and summaries going due when notes move between scopes

## 7. Skills and docs

- [ ] 7.1 `zettel-write` replacing `zettel-capture`: find before writing; titles as short statements of the point with the weak and good examples, descriptions as the one-line summary; the tags, hashtags, links and metadata guide, with notes linked by bare ID and no text; `--project` only for existing projects; filing and `zettel file inbox`; `zettel summarize` in the background when due
- [ ] 7.2 `zettel-search` replacing `zettel-recall`, with `find` filters and queries, `find <id>`, the `query:` line and the quoting form for Bash, PowerShell 7 and Windows PowerShell 5.1
- [ ] 7.3 Remove `zettel-migrate`; regenerate the plugin and Codex skills
- [ ] 7.4 README: the ownership principle, layout, note format, the tag set and its meanings, `repo`, `metadata`, kept keys, hashtags and links, `zettel.toml`, the disposable index and search, the summarizer, opening the archive in Obsidian or Foam, projects and entries, resolution, filing, CLI, cloning on another machine
- [ ] 7.5 `docs/migrating-vaults.md` for the user's existing vaults

## 8. Release

- [ ] 8.1 Version 0.4.0 in the CLI and plugin; `mise run check` on kdsk0-win11 and klap0-devuan
- [ ] 8.2 Open the fixture vault in Obsidian and in Foam and confirm every link and tag resolves as `zettel check` says, that `[[id|title]]` links show the title in both, `[[id\|title]]` in a table cell included, that editing another property in Obsidian keeps nested `metadata`, and that Foam, and Obsidian with the Front Matter Title plugin, show titles
- [ ] 8.3 Tag v0.4.0; install the binary, plugin and Codex skills on both machines, removing the old skill names
- [ ] 8.4 Move the archive's root `zettels/` and `summaries/` into `inbox/` and sync; have an agent write the titles and tags `check` lists as missing
- [ ] 8.5 With the user, file agent-zettelkasten, steam-twill, dotfiles and qhostty-deb into projects and move their existing notes
- [ ] 8.6 Choose with the user which vaults to migrate and into which scopes, then migrate them with the document
