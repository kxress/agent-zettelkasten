# Journal format

The archive keeps one Markdown file for each direct user request. Capture metadata lives in YAML frontmatter; the request body contains only the request. Entries are append-only except for minor transcription fixes.

## Paths

- Inbox captures: `zettelkasten/zettels/inbox/<capture-id>.md`
- Durable entries: `zettelkasten/zettels/YYYY/YYYY-MM/YYYY-MM-DD/<capture-id>.md`
- Durable entry template: `zettelkasten/templates/zettel.md`
- Approved tags: `zettelkasten/zettels/tags.json`

The entry date comes from `captured_utc`, not the local time zone. Keep `tags.json` as a JSON object of tag names and descriptions. Only listed tags are valid.

## Metadata

Durable entries store `title`, `summary`, `agent`, `harness`, `capture_id`, `session_id`, `captured_utc`, and `event_id` in frontmatter. Keep summaries concise and at or below 120 characters. Do not place a second metadata block in the request body.

## Commands

Run commands from the repository root with Node.js 20 or later:

```sh
node tools/zettelkasten.mjs catch-up
node tools/zettelkasten.mjs capture --manual --harness codexcli --agent Codex --prompt "Request text"
node tools/zettelkasten.mjs finalize --capture-id <id> --summary "Short summary"
node tools/zettelkasten.mjs check
```

`catch-up` prepares the inbox and reports captures that still need finalization. `finalize` moves one capture into the dated archive without overwriting an existing entry. `check` validates metadata and capture-ID uniqueness.

## Research

Use the `zettelkasten-research` skill for read-only research. Foam can provide search and graph navigation when installed and configured, but Markdown remains the source of truth. Journal edits use the capture and finalization commands.
