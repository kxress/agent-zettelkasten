# sync Specification

## Purpose

How the archive is committed, merged and pushed safely from several agents and machines.

## Requirements

### Requirement: Sync on every write
Every command that changes the archive SHALL commit, merge the remote branch and push, retrying when another machine pushes first.

#### Scenario: Remote moved
- **WHEN** the push is rejected because the remote has new commits
- **THEN** the CLI fetches, merges and pushes again, up to a fixed limit

#### Scenario: Offline
- **WHEN** the remote cannot be reached
- **THEN** `new` and `append` keep the note committed locally, warn and exit zero, and a later sync pushes it

### Requirement: One Git writer per machine
The CLI SHALL hold a lock during Git operations and SHALL recover a lock whose process is gone. It MUST NOT hold that lock while waiting for a model.

#### Scenario: Two agents capture together
- **WHEN** two agents create notes at the same time
- **THEN** both notes are committed without an index lock error

### Requirement: Conflict handling
The CLI SHALL keep both sides of note conflicts, take the upstream side of summary conflicts and stop on any other conflict.

#### Scenario: Topic conflict
- **WHEN** a topic file conflicts
- **THEN** the merge is aborted, local commits remain and the file is reported
