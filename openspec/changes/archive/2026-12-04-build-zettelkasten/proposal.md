## Why

Agents on several machines do work whose context is lost when the conversation ends. One Git-synced Markdown archive, written by any agent and compressed over time, keeps it cheaply.

This is the successor to `agent-zettelkasten`, built as a separate project. There is no migration path or tooling; people can have their agents move old notes.

## What Changes

- A `zettel` CLI that does the mechanical work: create, append and list notes, sync through Git, find stale summaries and regenerate them.
- A Claude Code plugin with capture and recall skills, generated from Rulesync sources. It has no hooks; the agent decides when to act.
- The same Rulesync skills can be generated for Codex and other agents.

The archive is a separate private Git repository. This repository holds only the tool.

## Capabilities

### New Capabilities
- `archive`: note layout, format, creation and amendment
- `sync`: Git synchronization between agents and machines
- `summaries`: daily, monthly and yearly summaries with content hashes
- `agent-plugin`: capture and recall skills

### Modified Capabilities

None.

## Impact

New code only. Needs Git, plus one agent CLI for summaries.
