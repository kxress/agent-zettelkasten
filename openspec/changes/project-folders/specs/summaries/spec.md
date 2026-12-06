## ADDED Requirements

### Requirement: Agent-written summaries
`zettel summarize` SHALL print each due summary whose children are all current, with the command that saves it and each child's key and content, list the due summaries that wait on children, and delete summaries of periods with no children. `zettel summarize --write <scope>/<key>` SHALL read a nonempty body from stdin, add front matter, keeping any `metadata` it replaces, and the children with their current hashes, write the summary and sync. The CLI MUST NOT run a model to write them.

#### Scenario: Day and month due
- **WHEN** November 30 and November are both due and the agent runs `zettel summarize`
- **THEN** only the daily summary's inputs are printed, and the month is listed as waiting

#### Scenario: Summary written
- **WHEN** an agent pipes a body to `zettel summarize --write desktop/2026-11-30` with `--title` and `--description`
- **THEN** `desktop/summaries/daily/2026/11/2026-11-30.md` holds them with a `#### Zettels` list of that day's notes and their hashes

#### Scenario: Empty input
- **WHEN** `--write` receives empty input
- **THEN** nothing is written and the command exits nonzero

## MODIFIED Requirements

### Requirement: Hierarchical summaries
Each scope, the inbox and every project, SHALL have daily summaries of its notes, monthly summaries of its daily summaries and yearly summaries of its monthly summaries, only for periods that have ended in UTC, covering only that scope's notes.

#### Scenario: Day ended
- **WHEN** yesterday has notes and no summary
- **THEN** its daily summary becomes due and `zettel summarize` prints its inputs

#### Scenario: Notes in two scopes on one day
- **WHEN** yesterday has notes in `inbox` and in project `desktop`
- **THEN** `inbox/summaries/daily/` and `desktop/summaries/daily/` each become due, for their own notes only

#### Scenario: Nothing to do
- **WHEN** every closed period is current
- **THEN** `zettel summarize` prints nothing

### Requirement: Pending summary notice
`zettel new` and `zettel sync` SHALL print a one-line notice when a summary is due in any scope.

#### Scenario: First note of a new day
- **WHEN** an agent creates a note and yesterday has no summary
- **THEN** the note is saved and the output suggests `zettel summarize`

### Requirement: Hashed references
Each summary SHALL end with a `#### Zettels`, `#### Days` or `#### Months` section that lists every child as a portable wikilink, by ID for notes and by full path for days and months, and an inline-code content hash, and SHALL be due when that list differs from its children's current hashes.

#### Scenario: Child changed
- **WHEN** a child is added, removed, edited or moved to another scope
- **THEN** its summary becomes due, followed by each ancestor once its child is rewritten

#### Scenario: Month lists its days
- **WHEN** `desktop/2026-11` is written
- **THEN** its `#### Days` list links `[[desktop/summaries/daily/2026/11/2026-11-30]]` and the other days by full path

#### Scenario: Line endings differ
- **WHEN** a child is checked out with CRLF instead of LF
- **THEN** its hash is unchanged

## REMOVED Requirements

### Requirement: Safe generation
**Reason**: The CLI no longer runs a summarizer; agents write summaries through `--write`.
**Migration**: Unset `ZETTEL_SUMMARIZER`; follow the `zettel-write` skill when summaries are due.
