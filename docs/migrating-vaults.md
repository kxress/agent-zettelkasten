# Migrating vaults

How to move notes from older stores into the archive: the v0.3 archive, project archives in `<repository>/zettelkasten/`, v1 request journals, and other Markdown vaults. It is a one-time job, done with an agent and checked by hand. Nothing here runs on its own.

Work on a machine whose archive is synced, run `zettel sync` first, and keep the old vault until step 5.

## 1. Inventory

For each vault, write down:

- where it is, and whether it is a Git repository with history worth keeping;
- how many notes it has (`find <vault> -name '*.md' | wc -l`, or `(Get-ChildItem <vault> -Recurse -Filter *.md).Count`);
- where each note's time comes from: an ID in the file name, a `date` key, a heading, the first Git commit of the file, or the file's modification time;
- which parts are notes, which are hand-written topics, and which are generated (summaries, indexes, daily logs) and can be dropped;
- attachments, and links between notes.

## 2. Map each part to a scope

Decide with the user which project, or the inbox, each part goes to. Create projects first, from the repository or folder they belong to:

```sh
cd <repository>
zettel file <project>
```

A vault about several subjects can be split by folder or tag. When in doubt, use the inbox; notes with a `repo` key are filed later, and the rest can be moved by hand.

- **v0.3 archive:** move its root `zettels/` and `summaries/` into `inbox/`, run `zettel sync`, and skip to step 4. Sync converts the `summary:` header into front matter.
- **Project archive (`<repository>/zettelkasten/`):** these are v0.3 notes too. Move `zettels/` into `<project>/zettels/` at the same relative paths, and `topics/` into `<project>/topics/`. Drop `summaries/`; `zettel summarize` rewrites them.
- **v1 request journals and other vaults:** convert them with a script, step 3.

## 3. Convert

A conversion script writes one file per note at `<scope>/zettels/yyyy/mm/dd/<id>.md`, where the ID is the note's original time in UTC, `yyyymmddThhmmssSSSZ`. Two notes with the same time need different milliseconds. The file starts with front matter:

```markdown
---
title: <a short statement of the note's point>
description: <a one-line summary>
tags: [<one or more of decision, discovery, problem, question, idea, reference, progress>]
metadata:
  source: <old vault and path>
---

<the original body>
```

- Keep the body as it was. Hashtags and links stay; rewrite only links that pointed at old file names, to the new IDs.
- Put facts from the old front matter, such as an author or a ticket, under `metadata`. Leave out `repo` unless the note is about one repository; filing uses it.
- Titles and tags need judgment, so an agent writes them, a batch at a time, from each note's content. The script can leave them out; `check` then lists what is missing.
- Topics go to `<scope>/topics/<name>.md` unchanged.

A sketch in Python, for a vault whose notes have a `date` key or a time in the file name:

```python
import pathlib, re, datetime as dt

def note_time(path, text):
    m = re.search(r"^date:\s*(.+)$", text, re.M)
    if m:
        return dt.datetime.fromisoformat(m.group(1).strip()).astimezone(dt.timezone.utc)
    return dt.datetime.fromtimestamp(path.stat().st_mtime, dt.timezone.utc)

def convert(vault, archive, scope):
    used = set()
    for path in sorted(pathlib.Path(vault).rglob("*.md")):
        text = path.read_text(encoding="utf-8")
        t = note_time(path, text)
        while t in used:  # IDs must be unique
            t += dt.timedelta(milliseconds=1)
        used.add(t)
        note_id = t.strftime("%Y%m%dT%H%M%S") + f"{t.microsecond // 1000:03d}Z"
        body = re.sub(r"\A---\n.*?\n---\n", "", text, flags=re.S).strip()
        out = pathlib.Path(archive, scope, "zettels", t.strftime("%Y/%m/%d"), note_id + ".md")
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(f"---\nmetadata:\n  source: {path.as_posix()!r}\n---\n\n{body}\n",
                       encoding="utf-8", newline="\n")
```

Run `zettel sync` after the script. It puts the front matter in order, redacts credentials and commits.

## 4. Check

```sh
zettel check
```

Fix what it reports: missing titles, descriptions and tags, unknown front matter keys, and files whose name or folder is not a UTC time. Then compare counts: the notes written should equal the notes in the old vault, less the generated files you dropped. Open a few converted notes in Obsidian and follow their links. Run `zettel summarize` to write the summaries of the new notes' days, months and years.

## 5. Remove the old vault

Once `check` is clean, the counts match and the archive has synced to every machine, delete the old vault or archive it outside the agents' reach. For a project archive, remove `zettelkasten/` from the repository in a commit of its own.
