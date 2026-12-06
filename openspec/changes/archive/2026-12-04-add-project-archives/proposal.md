## Why

Some notes belong to one project and should travel with its repository, so teammates and clones get them. The user still wants one place that holds everything they have worked on. v1 (`agent-zettelkasten` before 2026-12-03) also needs a way out, and the only migration path is a skill the user runs.

## What Changes

- A project can hold its own archive at `<repository>/zettelkasten/`. The CLI uses it when the current directory is inside that repository, unless `--user` is given.
- Project writes commit only `zettelkasten/` paths. Other staged work stays staged, project hooks run and nothing is pushed.
- Every project note is mirrored into the user archive under the same ID, then the user archive syncs.
- `zettel init --project` creates a project archive. `zettel new --at <time>` keeps an original timestamp, and `--no-sync` defers syncing for bulk imports.
- A `zettel-migrate` skill, run only on request, converts a v1 journal into a project archive and removes the v1 pack.

## Impact

- CLI: archive selection, project commits, mirroring, the new flags.
- Plugin: the capture and recall skills mention project archives; a new migrate skill.
