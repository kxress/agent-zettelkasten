## ADDED Requirements

### Requirement: Implicit Git setup
Before committing, the CLI SHALL create the archive folder, run `git init -b master` when it is not a repository, and add missing lines to `.gitattributes` (LF line endings, `merge=union` for `*/zettels/**` and `*/project.toml`) and `.gitignore` (`*/project.local.toml`). It SHALL print once that it created an archive.

#### Scenario: First note on a new machine
- **WHEN** `zettel new` runs and the archive folder does not exist
- **THEN** the folder and repository are created, the note is committed, the creation message is printed and the command exits zero

### Requirement: Never block
The CLI SHALL save notes and exit zero when the archive has no remote, the remote is unreachable, a merge stops on a conflict or no single project matches, and SHALL warn in each case except a missing remote.

#### Scenario: No remote
- **WHEN** the archive repository has no remote and a note is created
- **THEN** it is committed and nothing is printed about pushing

### Requirement: Tidy changed notes
`zettel sync` SHALL, before committing, tidy only the strict parts of notes and summaries changed since the last commit: front matter key order and value forms, LF endings, one final newline and credential redaction. It MUST NOT otherwise change bodies, `metadata` or other keys. It SHALL warn about missing titles, descriptions or labels, unknown labels, long titles or descriptions, top-level keys outside the allowed ones, lint findings, and notes whose name or folder is not a UTC ID.

#### Scenario: Hand-written note
- **WHEN** an agent writes a note with CRLF endings, a line ending in two spaces and `labels` as a block list, and runs `zettel sync`
- **THEN** the committed file has LF endings, `labels` on one line and both trailing spaces kept

### Requirement: Reads see other machines
`zettel find` and `zettel where` SHALL sync before reading, fetching only when the last fetch, judged by `.git/FETCH_HEAD`, is over a minute old, and SHALL warn and use the local copy when that fails. Commands that write SHALL always fetch.

#### Scenario: Note from another machine
- **WHEN** a note was pushed from another machine over a minute after the last fetch and an agent runs `zettel find`
- **THEN** the note is listed

#### Scenario: Searches in a row
- **WHEN** an agent runs `zettel find` five times within a minute
- **THEN** only the first contacts the remote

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
The CLI SHALL keep both sides of note and `project.toml` conflicts, take the upstream side of summary conflicts in every scope, and otherwise abort the merge, keep local commits and warn with the conflicting files.

#### Scenario: Topic conflict
- **WHEN** a topic file conflicts
- **THEN** the merge is aborted, local commits remain and the file is reported

#### Scenario: Project summary conflict
- **WHEN** `desktop/summaries/daily/2026/12/2026-12-03.md` conflicts
- **THEN** the upstream side is kept and the sync continues
