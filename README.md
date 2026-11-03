# Agent Zettelkasten

A Rulesync source pack that gives coding agents a request journal based on the capture, durable-entry, and read-only research practices in Project One. Codex CLI and Claude Code are the primary targets. OpenCode and Pi are included as additional Rulesync targets.

## Contents

- `.rulesync/` - canonical rules, skills, and prompt-capture hooks.
- `tools/zettelkasten.mjs` - dependency-free capture and journal commands.
- `zettelkasten/` - the Markdown archive and its entry template.
- `rulesync.jsonc` - project-level Rulesync targets and features.

## Use this repository directly

Install Node.js 20 or later and Rulesync in the environment that manages your agent configuration. From this repository, run:

```sh
rulesync generate
```

Rulesync writes agent-specific files at the repository root. Keep `.rulesync/` as the source of truth and regenerate after changing it.

## Add the pack to another repository

Copy `.rulesync/`, `tools/zettelkasten.mjs`, and `zettelkasten/` into the target repository. Merge the `targets`, `features`, and `outputRoots` values from `rulesync.jsonc` into the target's existing Rulesync configuration. Merge the two prompt-capture hook entries into its existing `.rulesync/hooks.jsonc`, then run `rulesync generate` in the target repository.

The hooks use project-relative paths. Keep `tools/zettelkasten.mjs` at that path, or update both hook commands and skill commands to match its new location. Review generated files before committing them.

## Request workflow

The Codex and Claude Code prompt hooks capture each submitted prompt into `zettelkasten/zettels/inbox/`. The archive stores one durable Markdown entry per request under a UTC year/month/day path. Common credential patterns are redacted during capture.

Before starting implementation, the agent runs `node tools/zettelkasten.mjs catch-up`, reads the current capture, and finalizes it:

```sh
node tools/zettelkasten.mjs finalize --capture-id <id> --summary "Short request summary"
```

For a manual capture, use `node tools/zettelkasten.mjs capture --manual --harness <name> --agent <name> --prompt "<request>"`. The `check` command validates archive metadata and duplicate IDs.

## Journal conventions

- `zettelkasten/zettels/inbox/` holds unfinalized captures.
- `zettelkasten/zettels/YYYY/YYYY-MM/YYYY-MM-DD/` holds durable entries.
- `zettelkasten/templates/zettel.md` defines the durable entry shape.
- `zettelkasten/zettels/tags.json` lists approved tags; an empty object means no tags are approved.
- Markdown is authoritative. Foam is an optional read-only search and graph layer.

See `zettelkasten/README.md` for the archive format and command details.
