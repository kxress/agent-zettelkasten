## ADDED Requirements

### Requirement: Markdown is the only source of truth
The Markdown files SHALL be the only source of truth. The CLI MAY keep a local SQLite index in `.git/zettel/` in the archive, holding only data derived from the files and never committed. Every command SHALL give the same results whether the index exists, is out of date or cannot be written, no command SHALL write data only to the index, and deleting `.git/zettel/` at any time MUST NOT lose data.

#### Scenario: Index deleted
- **WHEN** `.git/zettel/` is deleted and an agent runs `zettel find --tag steam`
- **THEN** the same notes are listed as before and the index is rebuilt

#### Scenario: Index cannot be written
- **WHEN** `.git/zettel/` is read-only and an agent runs `zettel find --tag steam`
- **THEN** the command warns once, builds the index in memory and lists the same notes

#### Scenario: Index never committed
- **WHEN** `zettel sync` commits and pushes
- **THEN** no file from `.git/zettel/` is in the commit, and a fresh clone has no index until its first command

### Requirement: Index freshness
Before answering, every command SHALL update the index from the files in one transaction: parse new files and files whose size or modification time changed, recheck by content hash the files modified within 2 seconds of being indexed, and drop deleted files. Results MUST NOT reflect a file's earlier content.

#### Scenario: Edited in an editor
- **WHEN** the user adds `#steam` to a note in Obsidian and an agent runs `zettel find --tag steam`
- **THEN** the note is listed

#### Scenario: Deleted by hand
- **WHEN** a note file is deleted outside the CLI
- **THEN** `zettel find` no longer lists it

#### Scenario: Note from a merge
- **WHEN** `zettel sync` merges a note from another machine
- **THEN** the next query lists it

#### Scenario: Same-second edit
- **WHEN** a note is indexed and then edited within the same second, keeping its size
- **THEN** the next query reflects the edit

### Requirement: Index rebuild and sharing
The CLI SHALL rebuild the index when it is missing, unreadable, corrupt or from another schema version, and SHALL let commands on one machine read the index while one of them updates it, without errors or partial results.

#### Scenario: Corrupt index
- **WHEN** `index.db` holds garbage
- **THEN** the next command rebuilds it, warns once and answers correctly

#### Scenario: New CLI version
- **WHEN** a CLI with a new index schema runs
- **THEN** it rebuilds the index and answers correctly

#### Scenario: Agents in parallel
- **WHEN** two agents run `zettel find` while a third runs `zettel new`
- **THEN** every command completes and each `find` lists complete results

### Requirement: Embeddings
The CLI SHALL embed each file's title, description and body with a static embedding model built into its binary and fixed per CLI version, when it indexes the file, and store the vectors in the index. It MUST NOT download a model, call a service or send note text off the machine. A different model SHALL rebuild the index.

#### Scenario: Offline machine
- **WHEN** the machine has no network, the index is deleted and an agent runs `zettel find "menus vanish"`
- **THEN** the index is rebuilt with embeddings and notes are ranked, with only the sync warning

#### Scenario: Only changed notes embedded
- **WHEN** one note changed since the last command
- **THEN** only that note is embedded

#### Scenario: Model changed
- **WHEN** a new CLI version builds in a different model
- **THEN** the index is rebuilt with it
