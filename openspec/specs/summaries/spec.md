# summaries Specification

## Purpose

Daily, monthly and yearly summaries built by a model and kept current through content hashes.

## Requirements

### Requirement: Hierarchical summaries
`zettel summarize` SHALL build daily summaries from notes, monthly summaries from daily summaries and yearly summaries from monthly summaries, only for periods that have ended in UTC.

#### Scenario: Day ended
- **WHEN** yesterday has notes and no summary
- **THEN** its daily summary is created and synced

#### Scenario: Nothing to do
- **WHEN** every closed period is current
- **THEN** no model is called

### Requirement: Pending summary notice
`zettel new`, `append` and `sync` SHALL print a one-line notice when a finished period needs a summary, and MUST NOT call a model.

#### Scenario: First note of a new day
- **WHEN** an agent creates a note and yesterday has no summary
- **THEN** the note is saved and the output suggests `zettel summarize`

### Requirement: Hashed references
Each summary SHALL end with a `#### Zettels`, `#### Days` or `#### Months` section that lists every child as a wikilink and an inline-code content hash.

#### Scenario: Child changed
- **WHEN** a child is added, removed or edited
- **THEN** its summary is regenerated, followed by each ancestor whose child hash changed

#### Scenario: Line endings differ
- **WHEN** a child is checked out with CRLF instead of LF
- **THEN** its hash is unchanged

### Requirement: Safe generation
The CLI SHALL pull before generating and replace a summary only after the summarizer exits zero with nonempty output.

#### Scenario: Summarizer fails
- **WHEN** the command fails or prints nothing
- **THEN** the existing file is unchanged and the next run tries again

#### Scenario: Children change during generation
- **WHEN** a note changes while the model is running
- **THEN** the summary records the hashes of the content that was sent, so it is detected as stale
