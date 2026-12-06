## ADDED Requirements

### Requirement: Project folders
Each top-level archive folder whose name does not start with `.` SHALL be a scope with `zettels/`, `summaries/` and `topics/`. `inbox` SHALL be the scope for notes in no project yet; every other folder SHALL be a project named by its folder. A name MUST match `[a-z0-9][a-z0-9._-]*` and MUST NOT be `zettels`, `summaries` or `topics`. The archive root SHALL hold no notes, summaries or topics.

#### Scenario: Note in a project
- **WHEN** an agent creates a note while the current directory resolves to project `desktop`
- **THEN** the note is written under `desktop/zettels/<yyyy>/<mm>/<dd>/`

#### Scenario: Project renamed
- **WHEN** the user renames a project folder and syncs
- **THEN** its notes, summaries and ID links keep working under the new name

### Requirement: Shared and local project config
A project MAY have a tracked `project.toml` that lists `repos`, and an untracked `project.local.toml` that lists `paths` and more `repos`. The CLI SHALL concatenate the lists of both files, ignore duplicates, and MUST NOT read `paths` from `project.toml`. Both files SHALL be optional.

#### Scenario: Local paths stay local
- **WHEN** a path is added on one machine and the archive syncs
- **THEN** `project.local.toml` is not committed and other machines do not see the path

#### Scenario: Both machines add a repository
- **WHEN** two machines each add a different entry to the same `project.toml` and sync
- **THEN** the merged file lists both entries and is valid TOML

### Requirement: Repository entries
A `repos` entry SHALL be a normalized remote, `host/path` without scheme, user, port, trailing slash or `.git` and with the host lowercased, optionally followed by `@<branch>`, the same form as a note's `reference`. In both parts `*` SHALL match any characters except `/`.

#### Scenario: Same repository, different URLs
- **WHEN** a project lists `github.com/kxress/x` and a repository's remote is `git@github.com:kxress/x.git`, `https://github.com/kxress/x` or `ssh://git@github.com:22/kxress/x.git`
- **THEN** the repository resolves to that project

#### Scenario: Pattern covers a new repository
- **WHEN** a project lists `github.com/kxress/steam-*` and a note is created in a new clone of `github.com/kxress/steam-icons`
- **THEN** the note is written to that project

#### Scenario: Branch entry
- **WHEN** a project lists `github.com/kxress/dotfiles@steam-*` and a note is created in a worktree of that repository on branch `steam-theme`
- **THEN** the note is written to that project, and a checkout on another branch does not match the entry

### Requirement: Project resolution
The CLI SHALL resolve a scope in this order: `--project`; inside the archive, the scope folder containing the current directory, else the inbox; inside a Git repository, over all its remotes, an entry whose branch matches, then an exact entry, then a pattern; a local path containing the repository's main location or the current directory, deepest first; else the inbox. Several projects at one step SHALL resolve to the inbox with a warning.

#### Scenario: Branch entry beats repository entry
- **WHEN** project `desktop` lists `github.com/kxress/dotfiles@steam-*`, project `dotfiles` lists `github.com/kxress/dotfiles`, and the current branch is `steam-theme`
- **THEN** the note is written to `desktop`

#### Scenario: Nested folder projects
- **WHEN** one project's local path contains another's and the current directory is inside both
- **THEN** it resolves to the project with the deeper path

#### Scenario: Two projects claim a repository
- **WHEN** a repository's remote is an exact entry in two projects
- **THEN** the note is saved in the inbox, the command exits zero and the warning names both projects

### Requirement: Main location
The main location of a repository SHALL be the parent of its Git common directory, or the common directory itself for a bare repository, so that every worktree of a repository matches the paths of its main checkout.

#### Scenario: Worktree elsewhere
- **WHEN** a repository whose main checkout is mapped only by path has a worktree in another folder, and an agent runs `zettel new` in the worktree
- **THEN** the note is written to that project

#### Scenario: Worktree of a bare repository
- **WHEN** the current directory is a worktree of a bare repository whose remote is listed by a project
- **THEN** it resolves to that project

### Requirement: Named projects
`--project <name>` and `zettel file <name>` SHALL create the project when it does not exist, with an empty `project.toml`, and SHALL warn without failing when the new name is within two edits of, or a prefix of, an existing project's name. `inbox` SHALL name the inbox.

#### Scenario: New project by name
- **WHEN** an agent runs `zettel new --project home-network` and no such folder exists
- **THEN** `home-network/` is created and the note is written in it

#### Scenario: Likely typo
- **WHEN** an agent runs `zettel new --project desktp` and `desktop` exists
- **THEN** `desktp/` is created, the note is written in it and the warning names `desktop`

### Requirement: Suggestions for unknown repositories
When `zettel new` or `zettel where` resolves to the inbox from outside the archive, the CLI SHALL warn and list up to three candidate projects, best first: projects holding notes from the same repository, projects of sibling repositories, then projects with an entry of the same owner sharing a name word. It SHALL print the `zettel file` command for the best one, or for a new project named after the repository.

#### Scenario: Sibling repository
- **WHEN** a note is created in an unmapped clone of `github.com/kxress/steam-icons` whose sibling folder `steam-twill` resolves to `desktop`
- **THEN** the note is in the inbox and the warning lists `desktop` first with `zettel file desktop`

#### Scenario: No candidate
- **WHEN** a note is created in an unmapped repository and no project relates to it
- **THEN** the warning suggests `zettel file <name>` with a name taken from the remote's last segment

### Requirement: Filing
`zettel file <project> [<reference>|<path>] [--branch]` SHALL map the source to the project, defaulting to the current repository or folder: a remote goes to `project.toml`, with `@<branch>` when the reference has one or with `--branch`, and a folder or remote-less repository goes to `project.local.toml` by its main location. It SHALL remove an identical entry from other projects, move matching inbox notes into the project, print the changes and sync.

#### Scenario: Repository filed
- **WHEN** the user runs `zettel file desktop` in a clone of `github.com/kxress/steam-icons` with three inbox notes from it
- **THEN** `desktop/project.toml` lists `github.com/kxress/steam-icons` and the three notes are in `desktop/zettels/`

#### Scenario: Repository moved between projects
- **WHEN** `github.com/kxress/x` is an entry of `a` and the user runs `zettel file b github.com/kxress/x`
- **THEN** the entry is in `b` only, and notes already in `a` stay there

#### Scenario: Only this branch
- **WHEN** the user runs `zettel file desktop --branch` in a worktree of `github.com/kxress/dotfiles` on branch `steam-theme`
- **THEN** `desktop/project.toml` lists `github.com/kxress/dotfiles@steam-theme`

### Requirement: Inbox filing on sync
`zettel sync` SHALL move inbox notes whose `reference` resolves to a project by its entries, and SHALL print, for each repository with three or more inbox notes, a notice with the `zettel file` command for its best candidate project.

#### Scenario: Mapping made on another machine
- **WHEN** another machine added a repository to a project and this machine's inbox holds notes from that repository
- **THEN** the next sync after the merge moves those notes into the project

#### Scenario: Repository collecting notes
- **WHEN** the inbox holds four notes from an unmapped repository
- **THEN** `zettel sync` prints a notice naming the repository and the `zettel file` command

### Requirement: Archive-wide IDs
Note IDs SHALL be unique across the inbox and every project.

#### Scenario: Same millisecond in two scopes
- **WHEN** a note with a given ID exists in one project and another note is created at the same time in a different scope
- **THEN** the new note takes the next free millisecond
