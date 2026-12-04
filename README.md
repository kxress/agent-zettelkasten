# Zettelkasten

A Git-synced Markdown Zettelkasten that coding agents write and read. `zettel` is the CLI; `plugin/` is a Claude Code plugin with two skills that tell agents when to use it. There are no hooks: the agent decides what to record.

It succeeds `agent-zettelkasten` as a separate project. There is no migration path; ask your agent to move old notes if you want them.

## Set up

Build with the pinned Go and put the binary on your PATH:

```sh
mise install
mise run build      # writes dist/zettel
```

Create the archive. It is a separate repository and should be private:

```sh
zettel init                 # local only
zettel init <remote-url>    # clone, or start from an empty remote
```

It lives in `zettelkasten` inside your Documents folder, or at `ZETTEL_HOME`. On Windows that is the real Documents folder, even when it has been moved to OneDrive or another drive. On Linux it follows `XDG_DOCUMENTS_DIR`. To add a remote later, run `zettel init <remote-url>` again.

Install the plugin from a checkout:

```sh
claude plugin marketplace add /path/to/this/repository
claude plugin install zettelkasten@zettelkasten
```

## Archive

```text
zettels/<yyyy>/<mm>/<dd>/<timestamp>.md   notes, dated in UTC
topics/<name>.md                          written only by you
```

A note is a summary line, a separator and Markdown:

```markdown
summary: The login bug came from a narrow cookie path
---

Body with [[wikilinks]] and #tags.
```

`zettel list --from 2026-12-01 --to 2026-12-03` reads dates as local days. Run `zettel help` for the rest.

Daily, monthly and yearly summaries are planned and not built yet. See `openspec/changes/build-zettelkasten/`.

## Sync

`new`, `append` and `sync` commit everything in the archive, merge the remote and push. Conflicting notes keep both sides. A topic conflict stops the sync and waits for you.

`new` and `append` redact text that looks like a credential. Direct edits are not checked.

## Develop

Edit skills in `.rulesync/`, then run `mise run generate`. `mise run check` runs everything. Keep the version in `cmd/zettel/main.go` and `plugin/.claude-plugin/plugin.json` the same.

If your mise config sets `enable_tools`, allow this repository's tools first:

```sh
export MISE_ENABLE_TOOLS='go,node,npm:rulesync,npm:@fission-ai/openspec'
```
