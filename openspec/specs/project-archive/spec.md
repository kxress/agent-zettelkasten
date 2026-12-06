# project-archive Specification

## Purpose

Archives kept inside project repositories and mirrored into the user archive.

## Requirements

### Requirement: Project archive selection
The CLI SHALL use `<toplevel>/zettelkasten/` when the current directory is inside a Git repository whose toplevel has `zettelkasten/.gitattributes`, and SHALL use the user archive otherwise or when `--user` is given.

#### Scenario: Inside a project
- **WHEN** an agent runs `zettel new` in a subfolder of a repository with a project archive
- **THEN** the note is written under that repository's `zettelkasten/zettels/`

#### Scenario: Forced user archive
- **WHEN** the same command runs with `--user`
- **THEN** the note is written to the user archive only

### Requirement: Project commits touch only notes
Project writes SHALL commit only paths under `zettelkasten/`, SHALL run the project's hooks, MUST NOT push and MUST NOT commit during a merge or rebase.

#### Scenario: Other work is staged
- **WHEN** a file outside `zettelkasten/` is staged and a note is created
- **THEN** the commit contains only the note and the other file is still staged

### Requirement: Propagation to the user archive
After each project write or sync, the CLI SHALL copy every project note that is missing or different in the user archive to the same path there, then sync the user archive. Deletions SHALL NOT propagate. A missing user archive SHALL be skipped without error.

#### Scenario: Teammate notes
- **WHEN** a pull brings notes from a teammate and the user runs `zettel sync` in the project
- **THEN** those notes appear in the user archive and are pushed with it

### Requirement: Explicit timestamps
`zettel new --at <time>` SHALL accept an RFC 3339 time or a note ID and use it for the ID, and `--no-sync` SHALL write the note without committing.

#### Scenario: Import keeps the date
- **WHEN** a note is created with `--at 2026-10-30T03:39:56Z`
- **THEN** its ID is `20261030T033956000Z`
