---
name: zettelkasten-capture
description: Capture, finalize, or review user request records in zettelkasten/.
---

# Zettelkasten capture

Tasks: Record one direct user request and move its capture into the durable journal.

### 1. Find the request capture

- Run `node tools/zettelkasten.mjs catch-up`.
- Read each Markdown capture in `zettelkasten/zettels/inbox/`.
- Match the current user request to its capture ID.
- When no capture exists, create a manual capture from the user's request.

### 2. Finalize the request

- Summarize the request in a direct phrase or sentence of 120 characters or fewer.
- Run `node tools/zettelkasten.mjs finalize --capture-id <id> --summary "<summary>"`.
- Confirm that the inbox capture moved to the dated archive.

### 3. Review the archive

- Run `node tools/zettelkasten.mjs check` when the user asks to validate the journal.
- Read `zettelkasten/README.md` before changing the archive layout.

## Manual capture

Use the exact request text as the prompt. The command redacts common credential patterns before it writes the capture.

Command:

```sh
node tools/zettelkasten.mjs capture --manual --harness <harness> --agent <agent> --prompt "<user request>"
```

## Reference files

When researching Zettelkasten topics or links, use the [read-only research workflow](../zettelkasten-research/SKILL.md).
