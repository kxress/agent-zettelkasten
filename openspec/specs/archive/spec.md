# archive Specification

## Purpose

The note format, where notes are stored, and the commands that create, list, locate and check them.

## Requirements

### Requirement: Note creation
`zettel new --summary <text>` SHALL read a UTF-8 Markdown body from stdin, or from `--file <path>`, and create `zettels/<yyyy>/<mm>/<dd>/<timestamp>.md`, dated in UTC with milliseconds, without overwriting an existing file.

#### Scenario: Note written
- **WHEN** an agent runs the command with a one-line summary and a body
- **THEN** the file contains `summary: <text>`, then `---`, then the body, and the command prints its path

#### Scenario: Simultaneous writers
- **WHEN** two agents on one machine pick the same timestamp
- **THEN** the second uses the next free millisecond and both notes exist

#### Scenario: Evening in a timezone behind UTC
- **WHEN** a note is created at 22:00 on December 3 at UTC-3
- **THEN** it is stored under `2026/12/04`

### Requirement: Local-time queries
`zettel list` SHALL interpret `--from` and `--to` as inclusive local dates and print each matching note's ID, local time and summary line.

#### Scenario: Local day spans two UTC days
- **WHEN** a user at UTC-3 lists December 3
- **THEN** the result includes the note stored under `2026/12/04` at 01:00 UTC and excludes notes before 03:00 UTC on December 3

### Requirement: Credential redaction
`zettel new` and `zettel append` SHALL replace recognizable credentials, such as private key blocks and known token formats, before writing, and SHALL warn when they do.

#### Scenario: Ordinary prose
- **WHEN** a body contains `token: expired`
- **THEN** the text is unchanged

### Requirement: Locating notes
`zettel path [id]` SHALL print the archive directory, or the path of one note.

#### Scenario: Agent searches the archive
- **WHEN** an agent runs `zettel path`
- **THEN** it gets a directory it can search with ordinary tools

### Requirement: Append only to unsummarized notes
`zettel append <id>` SHALL add stdin to a note only when no daily summary lists it.

#### Scenario: Already summarized
- **WHEN** a daily summary lists the note
- **THEN** the command changes nothing, exits nonzero and says to create a new note

### Requirement: Corrections
The CLI SHALL accept direct edits to a note of any date as normal changes.

#### Scenario: Old note corrected
- **WHEN** a summarized note is edited and `zettel sync` runs
- **THEN** the edit is committed and `zettel check` lists its daily summary as stale

### Requirement: Offline check
`zettel check` SHALL report malformed notes and missing or stale summaries without writing files, using the network or calling a model.

#### Scenario: Problem found
- **WHEN** a note has no summary line
- **THEN** the command names the file and exits nonzero
