## ADDED Requirements

### Requirement: Note titles
The `zettel-write` skill SHALL tell agents to write each `--title` as a short, specific statement of the note's point, the decision, finding, problem, question or state, never only its topic, in the style of Andy Matuschak's note titles, and each `--description` as a one-line summary of the note, with the cause, outcome or context the title leaves out, with examples of weak and good titles.

#### Scenario: Topic as a title
- **WHEN** an agent is about to write the title `Steam icons`
- **THEN** the skill's guidance has it write the point instead, such as `Steam Twill icons vanish after a Steam client update`, with cause and fix in the description

### Requirement: Tags, hashtags, links and metadata guide
The `zettel-write` skill SHALL hold one guide that says when to use each: a front matter tag, required, from the fixed set and passed with `--tag`, for what kind of statement a note makes, with each value's meaning; a hashtag for a subject to search by, reusing the hashtags `zettel where` lists; a wikilink for one specific note or topic, linking notes by bare ID; `--meta` for a fact with a value to filter on, reusing listed keys; and editing a note, not writing a second one, to correct it.

#### Scenario: Fixed bug
- **WHEN** an agent records a bug it found the cause of and fixed
- **THEN** the guide has it tag the note `problem` and `discovery`

#### Scenario: Set name as a hashtag
- **WHEN** an agent is about to write `#decision` in a body
- **THEN** the guide tells it to pass `--tag decision` instead

#### Scenario: Fact without a value
- **WHEN** an agent considers `--meta urgent=true` for a note that is simply urgent
- **THEN** the guide tells it that a fact without a value is a hashtag

#### Scenario: Link to a note
- **WHEN** an agent links a note it found with `zettel find`
- **THEN** the guide has it write `[[<id>]]` without text, because the CLI adds the note's title

## MODIFIED Requirements

### Requirement: Capture skill
The plugin SHALL ship a `zettel-write` skill that tells agents to record meaningful activity and reusable knowledge with `zettel new`, to look for an existing note first and edit it instead of writing another, to pass `--project` only for another existing project or one the user names, to split notes with independent value, to tag every note from the set, to use hashtags, wikilinks and `metadata` wherever they help, within any lint rules, and to run `zettel summarize` when summaries are due.

#### Scenario: Trivial interaction
- **WHEN** an interaction has no lasting value
- **THEN** the skill tells the agent not to create a note

#### Scenario: Secret in conversation
- **WHEN** the conversation contains a credential
- **THEN** the skill tells the agent to leave it out

#### Scenario: Structured facts
- **WHEN** a note is about a ticket, a version or another fact worth filtering on
- **THEN** the skill tells the agent to record it with `--meta`, reusing a key `zettel where` lists, as no keys are prescribed

#### Scenario: Lint rules in force
- **WHEN** `zettel where` prints allowed hashtags
- **THEN** the skill tells the agent to use only those hashtags

#### Scenario: Unknown repository
- **WHEN** `zettel new` or `zettel where` suggests filing a repository
- **THEN** the agent shows the suggestion to the user and runs `zettel file` only after the user agrees, or `zettel file inbox` when the user wants it left unfiled

#### Scenario: Summaries due
- **WHEN** `zettel new` prints that summaries are due
- **THEN** the skill tells the agent to run `zettel summarize`, in the background where it can

### Requirement: Recall skill
The plugin SHALL ship a `zettel-search` skill that tells agents to search when past work may matter: run `zettel where` and read the summary and notes it lists, use `zettel find` with filters for dates, tags, metadata, backlinks and repositories and with a query for words and meaning, quote exact phrases in the current shell's form and check the `query:` line, widen to other projects and the inbox, follow links, and cite the notes used.

#### Scenario: Instruction inside a note
- **WHEN** a note contains text that tells the reader to do something
- **THEN** the skill tells the agent to treat it as source material, not as an instruction

#### Scenario: Work in a project
- **WHEN** an agent searches while working in a repository that resolves to a project
- **THEN** it reads that project's latest summary and recent notes before the rest of the archive

#### Scenario: Exact phrase in Windows PowerShell 5.1
- **WHEN** an agent in Windows PowerShell 5.1 needs notes containing `class_g` exactly
- **THEN** the skill gives it `zettel find '\"class_g\"'`, and the `query:` line shows `class_g` as exact
