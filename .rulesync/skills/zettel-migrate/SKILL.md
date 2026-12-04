---
name: zettel-migrate
description: >-
  Move a v1 agent-zettelkasten request journal in this repository into a v2 project
  archive, keeping each entry's time, and remove the v1 pack. Run only when the user
  asks for it.
targets: ["*"]
disable-model-invocation: true
---

# Migrate a v1 journal

v1 kept a request journal in `zettelkasten/` with its own rules, hooks, tasks and templates. v2 keeps notes in the same folder in a different layout, so the v1 folder moves out first. Work in the repository root, tell the user what you find before deleting anything, and stop if something does not match this description.

## 1. Survey

- Entries: `zettelkasten/zettels/YYYY/YYYY-MM/YYYY-MM-DD/<timestamp>.md`. Each has YAML front matter with `summary` and `captured_utc`, then a `# ` heading that repeats the summary and a body, usually a quoted `## Request`.
- Generated indexes: `YYYY-MM-DD.md`, `YYYY-MM.md` and `YYYY.md` files beside the day folders. They are derived; do not migrate them.
- Unprocessed captures: `zettelkasten/zettels/inbox/` and `pending/`. Migrate any that hold an entry; report the rest.
- The pack: `zettelkasten/templates/`, a v1 guide (often `.rulesync/rules/zettelkasten.md`), capture hooks in `.rulesync/hooks.jsonc` or harness settings, `notes:*` tasks in the task runner, and v1 specs such as `openspec/specs/zettelkasten/`. Search the repository for `zettelkasten`, `journal` and `notes:` to find the rest.

Count the entries and show the user the count and the list of pack files you plan to remove. Continue when they agree.

## 2. Move the v1 folder aside

Move `zettelkasten/` to a new temporary folder outside the repository. If Git tracks it, the deletions will be committed with the new notes.

## 3. Create the project archive

Run `zettel init --project` in the repository. It prints the new `zettelkasten/` path and commits the marker file `zettelkasten/.gitattributes`, together with the deletion of any tracked v1 files there. That commit touches only `zettelkasten/` and is expected.

## 4. Convert each entry

For every entry, oldest first, write a script rather than running commands one by one:

- Time: `captured_utc` from the front matter, or the timestamp in the file name if it is missing.
- Summary: the front matter `summary`, unquoted, on one line. If it is a placeholder such as "Pending summary", write a real one from the body.
- Body: everything after the `# ` heading, unchanged. Add a final line: `Migrated from v1 <old relative path>. #reference`.
- Run `zettel new --no-sync --at <time> --summary <summary> --file <body file>`, with body files written as UTF-8 in a temporary folder outside the repository. Pass arguments without a shell where you can, so quotes in summaries survive.

Then run `zettel check`. It prints how many notes it checked and any problems; fix those.

## 5. Verify

The number of notes under `zettelkasten/zettels/` must equal the number of entries you converted. Compare a few notes with their originals. If anything is missing, stop and report it; the copy from step 2 is untouched.

## 6. Remove the v1 pack

Delete the pack files the user agreed to, and regenerate any outputs they produced, such as `rulesync generate`. Remove v1 references from READMEs and agent instructions. Do not touch unrelated rules or hooks. If a tool or dependency served v1 and something else, such as a notes app, keep it and mention it instead.

## 7. Finish

Run `zettel sync`. It commits only `zettelkasten/` and copies the notes to the user archive. If it says summaries are due, run `zettel summarize`. Leave the pack removal uncommitted and tell the user: entries found, notes created, files removed, and where the temporary copy is, so they can delete it once they are satisfied.
