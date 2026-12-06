## Context

The user archive is a whole Git repository that the CLI owns: it commits everything, merges and pushes. A project archive is a folder in someone else's repository, where the CLI owns only that folder.

## Decisions

**Detection.** From the current directory, `git rev-parse --show-toplevel` finds the repository. If `<toplevel>/zettelkasten/.gitattributes` exists, the project archive is used. The file is the marker: `zettel init --project` writes it, and an unrelated `zettelkasten` folder, such as a v1 journal, has none. Only the toplevel is checked; nested archives are not supported. `--user` skips detection.

**Project commits.** `git add --all -- zettelkasten`, then `git commit -m "Update zettelkasten" -- zettelkasten`. A pathspec commit records only those paths and leaves the rest of the index alone. Hooks run; if one fails, the note stays on disk and the CLI warns. No commit is attempted while a merge, rebase, cherry-pick or revert is in progress, or when HEAD is unborn. Nothing is fetched or pushed: the project's own workflow publishes it.

**Lock.** `zettel.lock` in `git rev-parse --absolute-git-dir`, so each worktree has its own, matching its index. Lock order is always project, then user.

**Mirroring.** After any project write or `sync`, every project note whose user-archive copy is missing or differs is copied to the same path in the user archive, and the user archive syncs. Mirroring all notes, not just the new one, picks up notes that teammates pushed. The project copy wins; deletions are not mirrored. If there is no user archive, mirroring is skipped silently, since a teammate may not use one. New project IDs are chosen to be free in both archives, so a mirror never overwrites an unrelated user note.

**Content.** The mirrored note is byte-identical. Provenance is not recorded in the note format; a later change can add it if recall needs it.

**Migration.** A skill, not a CLI command: v1 installs vary and an agent can read the old guide. `new --at` keeps v1 timestamps (v1 has whole seconds; collisions move to the next millisecond). `--no-sync` writes without committing, so 160 notes cost one commit and one push.

## Risks

- Mirroring walks the whole project archive on each write. That is fine for thousands of notes; revisit beyond that.
- A project hook that rewrites files can leave `zettelkasten/` dirty. The next write commits it.
