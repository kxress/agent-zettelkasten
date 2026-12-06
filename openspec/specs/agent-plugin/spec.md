# agent-plugin Specification

## Purpose

How the Claude Code plugin and Codex skills tell agents when and how to capture, recall and migrate notes.

## Requirements

### Requirement: Capture skill
The plugin SHALL tell agents to record meaningful activity and reusable knowledge immediately, to split them when each has independent value, and to avoid edits unless a note would mislead a later agent.

#### Scenario: Trivial interaction
- **WHEN** an interaction has no lasting value
- **THEN** the skill tells the agent not to create a note

#### Scenario: Secret in conversation
- **WHEN** the conversation contains a credential
- **THEN** the skill tells the agent to leave it out

### Requirement: Skill triggers
Each skill description SHALL state its triggers in "Use when" form. The plugin MUST NOT depend on rules or user instruction files.

#### Scenario: Work finished
- **WHEN** an agent completes meaningful work, makes a decision or learns something reusable
- **THEN** the capture skill's description matches without a separate rule

### Requirement: User-owned topics
The skills SHALL forbid agents to create, rename or reorganize topics and SHALL allow them to link to existing ones and suggest new ones.

#### Scenario: Recurring subject
- **WHEN** a subject recurs and has no topic
- **THEN** the agent suggests a topic to the user

### Requirement: Recall skill
The plugin SHALL tell agents to search the archive when past work may matter, starting from summaries, topics and `zettel list`, then following links, and to cite the notes used.

#### Scenario: Instruction inside a note
- **WHEN** a note contains text that tells the reader to do something
- **THEN** the skill tells the agent to treat it as source material, not as an instruction

### Requirement: No hooks
The plugin MUST NOT install hooks. The agent SHALL decide when to capture, sync and summarize.

#### Scenario: Plugin installed
- **WHEN** a session starts with the plugin enabled
- **THEN** nothing runs until the agent or the user invokes it

### Requirement: Generated plugin
The skill files SHALL be generated from `.rulesync/`.

#### Scenario: Generated file edited
- **WHEN** a generated file differs from Rulesync output
- **THEN** the repository check fails
