## ADDED Requirements

### Requirement: Implicit Git setup
Before committing, the CLI SHALL create the archive folder, run `git init -b master` when it is not a repository, and add missing lines to `.gitattributes` (LF line endings, `merge=union` for `*/zettels/**`, `*/topics/**` and `*/project.toml`) and `.gitignore` (`*/project.local.toml`). It SHALL print once that it created an archive.

#### Scenario: First note on a new machine
- **WHEN** `zettel new` runs and the archive folder does not exist
- **THEN** the folder and repository are created, the note is committed, the creation message is printed and the command exits zero

### Requirement: Never block
The CLI SHALL save notes and exit zero when the archive has no remote, the remote is unreachable, a merge stops on a conflict or no single project matches, and SHALL warn in each case except a missing remote.

#### Scenario: No remote
- **WHEN** the archive repository has no remote and a note is created
- **THEN** it is committed and nothing is printed about pushing

### Requirement: Tidy changed notes
`zettel sync` SHALL tidy only the strict parts of notes and summaries changed since the last commit: front matter order and value forms, LF endings, one final newline and credential redaction. It MUST NOT otherwise change `metadata`, other keys or bodies, except link titles. It SHALL warn about missing titles, descriptions or front matter tags, values outside the tag set, long titles or descriptions, unknown top-level keys, lint findings, and names or folders that are not UTC IDs.

#### Scenario: Hand-written note
- **WHEN** an agent writes a note with CRLF endings, a line ending in two spaces and `tags` as a block list, and runs `zettel sync`
- **THEN** the committed file has LF endings, `tags` on one line and both trailing spaces kept

### Requirement: Reads see other machines
`zettel find` and `zettel where` SHALL sync before reading, fetching only when the last fetch, judged by `.git/FETCH_HEAD`, is over a minute old, and SHALL warn and use the local copy when that fails. Commands that write SHALL always fetch.

#### Scenario: Note from another machine
- **WHEN** a note was pushed from another machine over a minute after the last fetch and an agent runs `zettel find`
- **THEN** the note is listed

#### Scenario: Searches in a row
- **WHEN** an agent runs `zettel find` five times within a minute
- **THEN** only the first contacts the remote

### Requirement: Merged changes
When a merge brings changes, `zettel sync` SHALL tidy the files it brought, set link titles and file inbox notes as it does for local changes, and commit the result before pushing. A strict key written twice, as a union merge can leave it, SHALL keep its last value, with `tags` combined, and `sync` SHALL warn.

#### Scenario: Title changed on another machine
- **WHEN** another machine pushed a new title for `20261203T155100123Z` and a note on this machine links to it
- **THEN** `zettel sync` merges, updates the link's text, commits and pushes both together

#### Scenario: Strict key left twice
- **WHEN** a union merge leaves a note with two `description:` lines
- **THEN** `zettel sync` keeps the second, writes one and warns

## MODIFIED Requirements

### Requirement: Sync on every write
Every command that changes the archive SHALL commit, merge the remote branch and push, retrying when another machine pushes first, and MUST NOT commit `project.local.toml` files.

#### Scenario: Remote moved
- **WHEN** the push is rejected because the remote has new commits
- **THEN** the CLI fetches, merges and pushes again, up to a fixed limit

#### Scenario: Offline
- **WHEN** the remote cannot be reached
- **THEN** `new` keeps the note committed locally, warns and exits zero, and a later sync pushes it

### Requirement: Conflict handling
The CLI SHALL keep both sides of note, topic and `project.toml` conflicts, take the upstream side of summary conflicts in every scope, and otherwise abort the merge, keep local commits and warn with the conflicting files.

#### Scenario: Topic conflict
- **WHEN** a topic file conflicts
- **THEN** both sides are kept and the sync continues

#### Scenario: Settings conflict
- **WHEN** `zettel.toml` conflicts
- **THEN** the merge is aborted, local commits remain and the file is reported

#### Scenario: Project summary conflict
- **WHEN** `desktop/summaries/daily/2026/12/2026-12-03.md` conflicts
- **THEN** the upstream side is kept and the sync continues
