## 1. Remove

- [x] 1.1 Delete `project.go`, `project_test.go`, mirroring, `--user`, `archive.project` and the two-archive lock order
- [x] 1.2 Remove `init`, `list`, `path`, `append`, the `version` command, `--at`, `--no-sync` and `--dry-run`; add `--version` and `--help`, with the tag set's meanings in `--help`

## 2. Spike

- [x] 2.1 SQLite driver: `modernc.org/sqlite` against `github.com/ncruces/go-sqlite3` for FTS5 with `porter` over `unicode61` without diacritics, JSON functions, WAL, process cold start and query time, and cross-compiling; measure on klap0-devuan and record the choice in design.md
- [x] 2.2 Embeddings: blink-8M against potion-base-8M on 20 real queries over the user's archive; read `normalize`, weights and any mapping tensors from the model's config; record the choice in design.md
- [x] 2.3 Parser: goldmark with the GFM table extension and the wikilink and hashtag extensions on `[[id\|title]]` in a table cell, `[[x#Heading#Sub]]`, the position of a link's text for splicing, `#` after a non-space and in bare URLs, and code; read Foam's parser and try Foam on `\|` in a table cell; record in design.md each correction the code needs

## 3. Note format

- [x] 3.1 Add a `scope` type (inbox or project) found from the top-level folders; reserved and invalid names; the same layout in every scope, inbox topics included, with a warning in `sync` and a report in `check`; make note, summary, link, check and search code take a scope
- [x] 3.2 Front matter: read both forms; top-level blocks, with `title`, `description`, `tags` and `repo` generated in that order and quoted by the YAML encoder, then `metadata`, `aliases`, `cssclasses`, `zettel.toml` `keys` and unknown keys copied as written; unknown keys warned and reported, never moved; `title:` and `description:` read as plain lines when the YAML is invalid; a strict key written twice keeps its last value, `tags` combined, with a warning; other repeated keys reported; topics free
- [x] 3.3 `repo` key (`<repository>@<branch>`) from the current repository in `new`, left out when the repository resolves to another scope; parsing it at the first `@`
- [x] 3.4 `metadata`: a free mapping kept untouched by tidy and `summarize`, redaction only, `check` for non-mappings; `new --meta <k>=<v>` with `.` nesting and one-line YAML values
- [x] 3.5 Parsing: goldmark with the table, wikilink (`go.abhg.dev/goldmark/wikilink`) and hashtag (Obsidian variant) extensions and the corrections task 2.3 recorded; front matter split off by hand; link text changed by splicing bytes at the parser's positions, never by re-rendering
- [x] 3.6 Front matter `tags`: a typed enumeration `decision discovery problem question idea reference progress` with built-in one-line meanings, not extendable, matched without case; at least one required on zettels (`new --tag` fails listing the meanings and pointing subjects to hashtags, `sync` warns, `check` reports), none on summaries, free on topics; hashtags never count; written as a one-line YAML flow array in the set's order without repeats, other values kept after them, read also from comma-separated strings, single values and block lists; v0.3 conversion copying vocabulary hashtags into `tags`, `#checkpoint` as `progress`, with the body unchanged
- [x] 3.7 `title` and `description`: required one-line strings on zettels and summaries, length warnings over 80 and 200 characters, v0.3 summary converted to `description`, `check` for missing ones; summaries need a `title` once `summarize` writes one (9.7)

## 4. Index

- [x] 4.1 `index.db` in `.git/zettel/`: files, tags marked as front matter or hashtag, `metadata` as JSON, links with their text and table flag, headings and blocks, path suffixes, FTS5; `user_version`; WAL, busy timeout and `BEGIN IMMEDIATE` updates
- [x] 4.2 Freshness: stat walk, parsing new and changed files, 2-second recheck by content hash, deletions; rebuild when missing, corrupt or from another version; the in-memory fallback, with one warning, running the same code; the vector column stays empty until 6.3

## 5. Hashtags, links and lint

- [x] 5.1 Hashtags: Obsidian syntax with `#` at a line start or after whitespace, nesting, case-insensitive matching; user-built, no suggestions or reports without a lint rule; `--tag` matching in `find` reuses `hashtagUnder` (9.2)
- [x] 5.2 Links: all forms, resolution by root path, relative path, unique suffix and folder index; broken, ambiguous, heading and block checks only under the `links` lint rule
- [x] 5.3 Portable links in everything the CLI writes; link targets in bodies never changed; summaries adopt `portableLink` in 9.7
- [x] 5.4 Link titles: set the text of every wikilink resolving to a zettel to its title, cleaned of `[`, `]`, `|` and backticks (`<title> > <heading>` for heading links, each heading for nested ones, the title for block links), replacing other text; `\|` as the separator in table cells; skip embeds, links within a note, links to summaries, topics and other files, missing IDs and zettels without a title; tests for a new note, a title edited by hand, a title arriving in a merge, custom text, a table cell, a link in code, each skipped case, a second sync changing nothing, and the same output with the index deleted; the merge case is tested with sync in 8.8
- [x] 5.5 `zettel.toml`: `keys`, and `[lint]` with `tags` (hashtags only, the tag set always allowed, nested allowed, case-insensitive), `metadata` and `links`; invalid for unknown keys and strict fields; findings as warnings in `new`/`sync`, reports in `check`, rules printed by `where`; `new`/`sync` warnings and `where` come with those commands
- [x] 5.6 Compatibility fixture vault covering the cases in Obsidian's and Foam's docs: `#1984`, `#y1984`, nested tags, one-line front matter `tags` listed with the hashtags in both editors' tag panes, nested `metadata`, `aliases`, code, URLs, `[[x#Heading#Sub]]`, `[[x#^block]]`, `[[id|title]]`, `[[id#Heading|title > Heading]]`, `[[id\|title]]` in a table, `![[x]]`, `[[/x]]`, `[[../x]]`, suffixes, folder index, ambiguous names
- [ ] 5.7 Tests: user-built content untouched by tidy (hard line breaks, link targets, `metadata` order and comments, kept and unknown keys), no reports without `zettel.toml`, each lint rule, a strict-field lint rule rejected, a `tags` rule not extending the tag set (all but the tidy cases are done; those wait for tidy in section 8)

## 6. Search

- [x] 6.1 Answer every query from the index: `find`, `where` (including hashtags and `metadata` keys in use), backlinks, link checks, link titles, lint, suggestions, filing, summary hashes, ID uniqueness; the queries are in `queries.go`, and section 9 wires the commands to them
- [x] 6.2 `find <query>...`: words joined into one query, quoted FTS5 terms, required phrases, `porter` over `unicode61` without diacritics, BM25 weights, snippets, the `query:` line; phrase-only queries list every match, others the best 20
- [x] 6.3 Embeddings: a converter pinned to a model revision and checksum writes the int8 model and vocabulary, committed with the MIT notice and built in with `go:embed`; BERT pre-tokenizer with accent stripping (`golang.org/x/text`) and WordPiece without special tokens, mean pooling and normalization as the model's config says, within a stated cosine tolerance of Model2Vec's vectors on golden texts; vectors in `index.db`; cosine ranking fused with BM25 by reciprocal rank; a note ID as the query, listed first
- [x] 6.4 Tests: every query gives the same results with the index deleted, unwritable, corrupt or from an older schema; edits, deletions and merges outside the CLI; same-second edit; parallel commands; queries with punctuation; quotes lost by the shell; embeddings on an offline machine; a model change
- [x] 6.5 Benchmark on a generated 10,000-note archive: cold build with embeddings, warm `find` with and without a query, `where` and `check`, including process start
  - `go test -bench . ./cmd/zettel` on klap0-devuan (i5-1035G7), 2026-12-06: cold build 3.5 s, warm open 43 ms, warm `find` by tag 53 ms, ranked query 114 ms, `where` counts 73 ms, `check` 386 ms, model load 6 ms. On Windows, cold build is 14 s, nearly all in opening freshly written files. Timing the whole process belongs to the commands in section 9.

## 7. Projects

- [ ] 7.1 Add `github.com/BurntSushi/toml`; load `repos` from `project.toml` and `paths` from `project.local.toml`, in every scope including the inbox, ignoring duplicates; write entries one per line, sorted
- [ ] 7.2 Remote normalization, `@<branch>` entries and matching `repo` values against entries, with table tests
- [ ] 7.3 Repository facts from one `git rev-parse` and one `git config` call; main location for normal and bare repositories
- [ ] 7.4 Resolution order: `--project` naming an existing scope, archive folders, branch entry, exact entry, pattern, deepest path, inbox; inbox entries; ambiguity warning; platform path comparison
- [ ] 7.5 `--project` errors listing the closest names; project creation only in `zettel file`, with the similar-name warning
- [ ] 7.6 Suggestions at the last resolution step: notes with the same `repo`, sibling `.git/config` files, owner and name words; suggested name for a new project
- [ ] 7.7 Tests: main checkout, worktree elsewhere, bare repository with a worktree, branch entry over repository entry, pattern for a new clone, two projects claiming a remote, nested paths, inside the archive, sibling suggestion, repository kept in the inbox, unknown `--project`

## 8. Sync

- [ ] 8.1 Implicit setup: folder, `git init -b master`, `.gitattributes` lines (LF, `merge=union` for `*/zettels/**`, `*/topics/**` and `*/project.toml`) and the `.gitignore` line, creation message
- [ ] 8.2 Never block: no remote, unreachable remote, conflicts and ambiguous projects warn and exit zero
- [ ] 8.3 Tidy only the strict parts of changed notes and summaries: front matter order and forms, LF, final newline, redaction; bodies, `metadata` and other keys untouched; warn on missing front matter tags or values outside the set, unknown keys, lint findings and placement; then link titles across the archive
- [ ] 8.4 File inbox notes whose `repo` resolves to a project
- [ ] 8.5 Union merge of notes, topics and `project.toml`; upstream side for summary conflicts in every scope; abort for anything else
- [ ] 8.6 After a merge that brought changes, tidy, set link titles and file inbox notes for what it brought, and commit before pushing; push retries go back to the fetch
- [ ] 8.7 Reads fetch only when `.git/FETCH_HEAD` is over a minute old; writes always fetch
- [ ] 8.8 Tests: fresh folder, no remote, hand-written CRLF note, old header conversion, pasted key redacted, project summary conflict, topic conflict, a title changed on another machine reaching linking notes before the push, a strict key left twice by a union merge, two machines adding entries, mapping from another machine filing inbox notes, five reads in a minute

## 9. Commands

- [ ] 9.1 `new` with required `--title`, `--description` and `--tag`, `--meta`, `--file`, `--project`, an ID unused in every scope, absolute path, scope and reason output, suggestions, lint warnings, summary notice and implicit sync
- [ ] 9.2 `find [<query>...]` listing zettels only, printing the archive folder, then paths from the root with local time, title, description and snippets, newest first without a query; `--date` days, months, years and ranges, `--tag` matching front matter tags and hashtags, `--meta <k>[=<v>]` matching values and list items, `--links-to`, `--repo`, `--project` and `--all`; every scope, said in the output, when the directory resolves to no project; syncing first
- [ ] 9.3 `where` overview with the tag set's meanings, hashtags and `metadata` keys in use and lint rules, syncing first
- [ ] 9.4 `file <project> [<repo> | @<branch> | <path>]`: entries, branch patterns, `inbox`, moving entries between scopes, moving inbox notes, sync
- [ ] 9.5 `check` over every scope: placement, front matter, unknown and repeated keys, front matter tags, lint findings, summaries, folder names, project config, `zettel.toml`, Git settings files
- [ ] 9.6 `summarize`: keep the `ZETTEL_SUMMARIZER` runner; sync first; new prompt with each child's link, title, description and content, asking for front matter with `title` and `description` and a body; check the reply, set link titles in it, add the child list with note titles and the hashes sent, keep `metadata`; write days, then months, then years; delete empty-period summaries; warn on failures and leave them due
- [ ] 9.7 Tests for each command, including a summary cascade inside a project with a fake summarizer, a reply that links a note by bare ID leaving nothing due after one run, a reply without a title, and summaries going due when notes move between scopes

## 10. Skills and docs

- [ ] 10.1 `zettel-write` replacing `zettel-capture`: find before writing; titles as short statements of the point with the weak and good examples, descriptions as the one-line summary; the tags, hashtags, links and metadata guide, with notes linked by bare ID and no text; the body in a UTF-8 file with `--file` in PowerShell; `--project` only for existing projects; filing and `zettel file inbox`; `zettel summarize` in the background when due
- [ ] 10.2 `zettel-search` replacing `zettel-recall`, with `find` filters and queries, `find <id>`, the `query:` line and the quoting form for Bash, PowerShell 7 and Windows PowerShell 5.1
- [ ] 10.3 Remove `zettel-migrate`; regenerate the plugin and Codex skills
- [ ] 10.4 README: the ownership principle, layout, note format, the tag set and its meanings, `repo`, `metadata`, kept keys, hashtags and links, link titles, `zettel.toml`, the disposable index and search, the summarizer, opening the archive in Obsidian or Foam, projects and entries, resolution, filing, CLI, cloning on another machine
- [ ] 10.5 `docs/migrating-vaults.md` for the user's existing vaults

## 11. Release

- [ ] 11.1 Version 0.4.0 in the CLI and plugin; `mise run check` on kdsk0-win11 and klap0-devuan
- [ ] 11.2 Open the fixture vault in Obsidian and confirm every link and tag resolves as `zettel check` says, that `[[id|title]]` links show the title, `[[id\|title]]` in a table cell included, that editing another property keeps nested `metadata`, and that the Front Matter Title plugin shows titles. Foam is secondary and is not tested by hand; its compatibility rests on its parser source, which task 2.3 read
- [ ] 11.3 Tag v0.4.0; install the binary, plugin and Codex skills on both machines, removing the old skill names
- [ ] 11.4 Move the archive's root `zettels/` and `summaries/` into `inbox/` and sync; have an agent write the titles and tags `check` lists as missing
- [ ] 11.5 With the user, file agent-zettelkasten, steam-twill, dotfiles and qhostty-deb into projects and move their existing notes
- [ ] 11.6 Choose with the user which vaults to migrate and into which scopes, then migrate them with the document
