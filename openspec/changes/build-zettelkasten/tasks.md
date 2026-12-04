## 1. Foundation

- [x] 1.1 Settle the design questions
- [x] 1.2 Go module, pinned tools and check tasks in mise.toml
- [x] 1.3 Plugin manifest and marketplace file

## 2. Archive and sync

- [x] 2.1 Paths, note format and redaction, with tests
- [x] 2.2 `zettel init`, `new`, `append`, `list` and `path`, with UTC/local boundary tests
- [x] 2.3 Lock, commit, merge, push and conflict rules; test with two clones and a local bare remote
- [x] 2.4 `zettel sync` and `check` (note format)

## 3. Plugin

- [x] 3.1 Capture and recall skills in `.rulesync/`; generate the plugin
- [x] 3.2 `claude plugin validate`, then a real session with `--plugin-dir`
- [x] 3.3 README
- [x] 3.4 Trial on real work; tune the skill triggers

## 4. Summaries

- [x] 4.1 Content hashes and staleness detection across the three levels
- [x] 4.2 `zettel summarize`, the pending notice and summary checks; test with a fake summarizer
- [x] 4.3 Prompts
- [x] 4.4 One real run with `claude -p`

## 5. Rollout

- [x] 5.1 Create the kxress remotes: public `agent-zettelkasten`, private `zettelkasten` for the notes
- [x] 5.2 Release workflow for Windows, Linux and macOS binaries
- [x] 5.3 Generate the skills for Codex
- [x] 5.5 Test the Codex skills in Codex
- [ ] 5.4 Install on each machine and confirm notes travel between two of them
