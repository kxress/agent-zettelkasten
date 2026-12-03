## 1. Foundation

- [x] 1.1 Settle the design questions
- [ ] 1.2 Go module, pinned tools and check tasks in mise.toml
- [ ] 1.3 Plugin manifest and marketplace file

## 2. Archive and sync

- [ ] 2.1 Paths, note format and redaction, with tests
- [ ] 2.2 `zettel init`, `new`, `append`, `list` and `path`, with UTC/local boundary tests
- [ ] 2.3 Lock, commit, merge, push and conflict rules; test with two clones and a local bare remote
- [ ] 2.4 `zettel sync` and `check` (note format)

## 3. Plugin

- [ ] 3.1 Capture and recall skills in `.rulesync/`; generate the plugin
- [ ] 3.2 `claude plugin validate`, then a real session with `--plugin-dir`
- [ ] 3.3 README
- [ ] 3.4 Trial on real work; tune the skill triggers

## 4. Summaries

- [ ] 4.1 Content hashes and staleness detection across the three levels
- [ ] 4.2 `zettel summarize`, the pending notice and summary checks; test with a fake summarizer
- [ ] 4.3 Prompts, then one real run with `claude -p`

## 5. Rollout

- [ ] 5.1 Create the kxress remotes after the user confirms names and visibility
- [ ] 5.2 Release workflow for Windows, Linux and macOS binaries
- [ ] 5.3 Generate the skills for Codex and test them there
- [ ] 5.4 Install on each machine and confirm notes travel between two of them
