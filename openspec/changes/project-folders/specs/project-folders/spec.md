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
A scope, the inbox included, MAY have a tracked `project.toml` that lists `repos` and an untracked `project.local.toml` that lists `paths`. The CLI SHALL ignore duplicate entries, MUST NOT read `paths` from `project.toml` or `repos` from `project.local.toml`, and `check` SHALL report them. Both files SHALL be optional.

#### Scenario: Local paths stay local
- **WHEN** a path is added on one machine and the archive syncs
- **THEN** `project.local.toml` is not committed and other machines do not see the path

#### Scenario: Both machines add a repository
- **WHEN** two machines each add a different entry to the same `project.toml` and sync
- **THEN** the merged file lists both entries and is valid TOML

### Requirement: Repository entries
A `repos` entry SHALL be a normalized remote, `host/path` without scheme, user, port, trailing slash or `.git` and with the host lowercased, optionally followed by `@<branch>`, the same form as a note's `repo`. In both parts `*` SHALL match any characters except `/`.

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
The CLI SHALL resolve a scope in this order: `--project`; inside the archive, the scope folder containing the current directory, else the inbox; inside a Git repository, over all its remotes and every scope's entries, the inbox's included, an entry whose branch matches, then an exact entry, then a pattern; a local path containing the repository's main location or the current directory, deepest first; else the inbox. Several scopes at one step SHALL resolve to the inbox with a warning.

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
`--project <name>` SHALL name an existing project, or `inbox` for the inbox, and SHALL otherwise fail, listing the closest project names. Only `zettel file` SHALL create a project, with an empty `project.toml`, and it SHALL warn without failing when the new name is within two edits of, or a prefix of, an existing project's name.

#### Scenario: Unknown project
- **WHEN** an agent runs `zettel new --project desktp` and only `desktop` exists
- **THEN** no note is written, the command exits nonzero and the error names `desktop`

#### Scenario: Project created by filing
- **WHEN** the user runs `zettel file home-network` and no such folder exists
- **THEN** `home-network/` is created with the current repository in its `project.toml`

#### Scenario: Likely typo when filing
- **WHEN** the user runs `zettel file desktp` and `desktop` exists
- **THEN** `desktp/` is created and the warning names `desktop`

### Requirement: Suggestions for unknown repositories
When `zettel new` or `zettel where` falls through to the inbox at the last step of resolution, the CLI SHALL warn and list up to three candidate projects, best first: projects holding notes whose `repo` names the same repository, projects of sibling repositories, then projects with an entry of the same owner sharing a name word. It SHALL print the `zettel file` command for the best one, or for a new project named after the repository.

#### Scenario: Sibling repository
- **WHEN** a note is created in an unmapped clone of `github.com/kxress/steam-icons` whose sibling folder `steam-twill` resolves to `desktop`
- **THEN** the note is in the inbox and the warning lists `desktop` first with `zettel file desktop`

#### Scenario: No candidate
- **WHEN** a note is created in an unmapped repository and no project relates to it
- **THEN** the warning suggests `zettel file <name>` with a name taken from the remote's last segment

### Requirement: Filing
`zettel file <scope> [<repo> | @<branch> | <path>]` SHALL map the source, by default the current repository or folder, to the scope: a remote goes to `project.toml` with the branch when the argument has one, `@<branch>` alone meaning the current repository, and a folder or remote-less repository goes to `project.local.toml` by its main location. It SHALL remove an identical entry from other scopes, move matching inbox notes into the scope, print the changes and sync.

#### Scenario: Repository filed
- **WHEN** the user runs `zettel file desktop` in a clone of `github.com/kxress/steam-icons` with three inbox notes from it
- **THEN** `desktop/project.toml` lists `github.com/kxress/steam-icons` and the three notes are in `desktop/zettels/`

#### Scenario: Repository moved between projects
- **WHEN** `github.com/kxress/x` is an entry of `a` and the user runs `zettel file b github.com/kxress/x`
- **THEN** the entry is in `b` only, and notes already in `a` stay there

#### Scenario: Some branches only
- **WHEN** the user runs `zettel file desktop @steam-*` in a worktree of `github.com/kxress/dotfiles`
- **THEN** `desktop/project.toml` lists `github.com/kxress/dotfiles@steam-*`

#### Scenario: Kept in the inbox
- **WHEN** the user runs `zettel file inbox` in an unmapped clone of `github.com/kxress/scratch`
- **THEN** `inbox/project.toml` lists it, its notes stay in the inbox, and `new` and `where` no longer print suggestions there

### Requirement: Inbox filing on sync
`zettel sync` SHALL move inbox notes whose `repo` resolves to a project by its entries.

#### Scenario: Mapping made on another machine
- **WHEN** another machine added a repository to a project and this machine's inbox holds notes from that repository
- **THEN** the sync that merges it moves those notes into the project and pushes the move

### Requirement: Archive-wide IDs
Note IDs SHALL be unique across the inbox and every project.

#### Scenario: Same millisecond in two scopes
- **WHEN** a note with a given ID exists in one project and another note is created at the same time in a different scope
- **THEN** the new note takes the next free millisecond
