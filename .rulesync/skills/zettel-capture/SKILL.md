---
name: zettel-capture
description: >-
  Record a note in the user's Zettelkasten, the memory shared by all their agents.
  Use when you have fixed a bug, finished a task, found a cause or learned something
  reusable, and whenever the user states a decision, reason or constraint. The user
  expects this without asking: invoke it before your final reply. Skip only trivial
  exchanges, such as quick factual questions and typo fixes.
targets: ["*"]
---

# Zettel capture

You decide what is worth a note. Most meaningful interactions are; small talk, trivial edits and facts already recorded are not.

## Write a note

In Bash:

```sh
zettel new --summary "One line that makes sense on its own" <<'EOF'
What happened or what is true, why, and the outcome. #decision
EOF
```

In PowerShell, write the body to a temporary UTF-8 file outside the repository and pass `--file <path>`, because piping can corrupt non-ASCII text. The command saves, commits and syncs. If it warns that syncing failed, the note is safe and a later sync sends it.

- Write for an agent with no access to this conversation: name the project, paths, versions and reasons.
- Record activity (what was done, decided, found) and knowledge (what is reusable). Write two linked notes when each has value alone.
- Link related notes by ID, for example `[[20261203T155100123Z]]`, and existing topics by name, for example `[[reporting]]`.
- Leave out passwords, tokens, keys and other secrets. Redaction is only a backstop.

## Tags

Optional. Use only these: `#decision` `#discovery` `#problem` `#question` `#idea` `#reference` `#correction` `#checkpoint`.

`#checkpoint` marks a self-contained snapshot of where a subject stands. Use it sparingly and link the notes it draws on.

## Change a note

Prefer a new note. Change an old one only when:

- It is recent and needs more context: `zettel append <id>`, with the text on stdin or in `--file`. If the command says the note is already summarized, create a new note that links to it.
- It is wrong and would mislead a later agent, whatever its age: edit the file at `zettel path <id>`, then run `zettel sync`.

Do not edit for wording, formatting or completeness.

## Topics

Files in `topics/` belong to the user. Link to them, but never create, rename, reorganize or edit them. If a subject keeps coming up and has no topic, suggest one to the user.

## If `zettel` fails

If the command is missing or there is no archive, tell the user once and carry on with the task. Do not install it or create an archive without being asked.
