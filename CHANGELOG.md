# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

Entries wait in [changelog.d](changelog.d/) until the release: `go run ./tools/releasenotes -pending` shows them.

## [0.2.0] - 2026-12-12

Safer pull requests and coding agents: a deep `ship doctor`, a review risk and suggested reviewers in `ship preview`, overlaps with open pull requests caught before the push, one commit per intent, checkpoints you can rewind or take while you edit, rules per coding agent, and `ship release plan`. Built with the patched Go 1.27.5.

### Added

- `ship doctor --deep` also checks what would fail later: the token's scopes against what the repository needs (`SHIP-E0317`, `SHIP-W0318`), the rulesets that would refuse the branch or its commits, and the project's checks, run once; what it cannot check is reported (`SHIP-W0319`). `ship_doctor` takes `deep` (#54).
- `ship uninstall`: removes `.git/ship` and the `ship-it` entry of the agent files `ship mcp install` wrote, keeping the other servers; `--user` removes your configuration, cache and logs. It lists everything first and asks, defaulting to no; `--dry-run` only lists (#55).
- `ship preview` suggests reviewers: the code owners of the changed files, from the base branch's `CODEOWNERS` read with GitHub's rules, and the three people who changed these files most in the last 6 months, you and bots left out. Nobody is asked (#46).
- `ship bug`: a bug report built from a past run's scrubbed journal, by default the last that failed, written next to it for you to read, then a prefilled issue opened in your browser once you agree. ship sends nothing itself (#53).
- `ship log --agent [<name>]`: what AI agents did, or one of them. Every operation made through `ship mcp` records the agent, named by `--client` (which `ship mcp install` now writes) or by the agent's handshake (#49).
- `ship preview` ends with a review risk (low, medium, high) and the facts behind it: the size, source changed without tests, sensitive paths (`ship.pullRequest.sensitivePaths`), removals (#45).
- Pull requests get an `area/<scope>` label from their commit scope when the repository has it (`✨ feat(cli): …` gets `area/cli`), in `ship publish` and `ship label` (#127).
- `ship preview`: the pull request `ship publish` would open (title, body, labels, base, warnings), rehearsed by the publication itself, without sending anything (#44).
- Conflicts seen early: before pushing, `ship publish` warns when an open pull request into the same base changes the same or adjacent lines (`SHIP-W0619`), and `ship status` lists them (`ship.publish.overlaps`, on by default) (#40).
- The pull request body sums up the diff: the files added, changed, renamed and removed, and the declarations added and removed (`ship.pullRequest.sections.changes`, on by default) (#32).
- `ship roadmap sync` keeps what people write in an issue below its `Tracked in ROADMAP.md` line: the file owns the title and the summary, the issue can hold the details for contributors.
- `ship.agents`: rules per coding agent working through `ship mcp`, and `"*"` for every agent. `tools` lists the `ship_*` tools it may call (the others are hidden and refused, `SHIP-E0802`); `protectedPaths` lists files it may not deliver (`SHIP-E0803`, a human delivers them). An organisation policy can enforce them (#48).
- Coding agents name their own work: `ship_plan` returns the repository's `conventions` (title and branch formats, commit types, scopes, limits), and the skill tells the agent to always propose its title and branch. A refused proposal lists every rule it breaks and proposes a title and a branch that pass, the agent's wording kept when a correction cannot change its meaning (#33).
- One commit per intent: when the work does several things (a rename, formatting, a feature with its tests, the rest), the line-by-line review (`--plain`) proposes one commit for each, a file split hunk by hunk when needed. The last commit leaves the files exactly as they are, `ship undo` takes them all back, and work changed since the review is refused (`SHIP-E0202`) (#34).
- The review screen shows the commits of a split by intent: edit each title, move a change to another commit, reorder and merge commits, or switch back to one commit. The line-by-line review (`--plain`) takes the same changes as short commands (`1.2 3`, `up 2`, `merge 1 2`) (#36).
- `ship rewind`: goes back to a recent checkpoint picked from a list that shows the files changed in each, after showing exactly the files it writes back; `ship undo` right after puts every file back as it was (#39).
- `ship skill install`: ship-it's Agent Skill, a `SKILL.md` that tells coding agents how to deliver work with ship-it and what to leave to a human, written in `.agents/skills` (Codex, Cursor, VS Code) and `.claude/skills` (Claude Code). `ship mcp install` writes it too (`--no-skill` leaves it out), `ship undo` and `ship uninstall` remove it, and a `SKILL.md` of your own is never replaced (#50).
- `ship watch`: a checkpoint after each pause in your edits, until Ctrl+C, and none while nothing changes; `ship rewind` goes back to one. `ship gc` keeps them apart from the checkpoints of operations, 48 hours and 200 at most (`ship.watch.pauseSeconds`, `ship.watch.keepHours`, `ship.watch.keepMax`) (#38).
- `ship release plan` shows the next release of `HEAD`: its version, computed from the commits since the last release tag, the commits that decide it, and its notes, from `changelog.d/` or from the commits.

### Changed

- `publish`, `tidy`, `init`, `label` and `check gates` accept `--yes` (`-y`), like the other commands that write, so scripts and agents can pass it everywhere; `ship publish --yes` opens a draft, as `ship --yes` does (#122, thanks @chiragjangiir).

### Fixed

- The warning about open pull requests that change the same lines keeps every hunk of a file a diff lists twice, and `ship doctor` no longer reads a git version with a negative part; both found by new fuzz tests (#132, thanks @chiragjangiir).

### Security

- Built with Go 1.27.5, which fixes GO-2026-7038 in `encoding/json` and GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`. ship sends requests to GitHub and decodes its JSON answers, so the fixed standard library matters on its call paths.

## [0.1.2] - 2026-11-13

Fixes for scripts and installs, a readable crash report, and the patched Go standard library. Thanks to our first contributors, @painbaba, @indraoverflow and @Arismonx.

### Fixed

- `ship version` prints the version alone when `go install` built it, instead of `(none, unknown)` (#107, thanks @painbaba).
- `ship stack sync` and `ship stack publish` accept `--yes` and `-y`, like `ship stack merge`; scripts that passed it stopped with exit code 64 (#108, thanks @indraoverflow; #137, thanks @Arismonx).
- A panic in one of the lookups `ship status` runs in parallel crashed with "fatal error: unknown caller pc" on Windows; it is now reported with its value and the goroutine's stack, so that the crash can be found (#116, see #104).

### Security

- Built with Go 1.27.4, which fixes GO-2026-6859 in `net/http`. The flaw is an HTTP/1 server crash and ship runs no server, but `govulncheck` finds the affected functions on its call paths, so the release is rebuilt with the fixed standard library (#113).

## [0.1.1] - 2026-11-07

Fixes found by running ship-it on real repositories, and a safer secret fingerprint. Released from the `release/0.1` branch: the additions above wait for 0.2.

### Fixed

- `ship log` and `ship status` showed raw message keys after a stack, a stack sync or merge, a roadmap sync, a fix or a tidy; `ship status` said `ship undo` refuses a publication, though it closes it once you confirm, and showed "unknown (offline)" for the default branch (#17).
- `ship stack` put a test file and the file it tests in two layers, so the bottom pull request did not build; a test file now stays with its subject (#18).
- `ship roadmap sync` failed on a milestone without a due date (#19), and on an issue that GitHub's "Auto-add sub-issues to project" workflow had already put on the board (#81).

### Security

- The fingerprint of a secret finding, which `ship.secrets.allow` lists, is now a PBKDF2-HMAC-SHA256 of the value (600 000 iterations, salted with the rule id) instead of a plain SHA-256: a fingerprint committed in `.github/ship.json` no longer lets anyone find a weak secret back by brute force. The fingerprints of 0.1 are still accepted during 0.x; ship prints the new one to replace them.

## [0.1.0] - 2026-11-07

First release.

### Delivering work

- `ship`: plan, review screen, checkpoint, branch, commit, checks, push and pull request in one command. `ship plan` shows the plan and changes nothing; `--local` stops after the commit; `ship publish` pushes later.
- `--only` delivers part of the work; above `ship.pullRequest.maxLines` the plan suggests a split by area.
- `--why` and `--tested` go into the commit body, a `Tested:` trailer and the pull request.
- `--dry-run` on every command that writes, with the exit code the real run would have.

### Pull requests

- From a fork: ship pushes to your fork and opens the pull request on the parent repository.
- The body is built from the commit messages and the repository's pull request template; the checks that ran and the linked issue are listed.
- `kind/*` and `size/*` labels when the repository has them.
- AI assistance is disclosed the way the repository asks.
- Drafts when nobody reviewed the plan in a terminal, and always for AI agents.

### Conventions

- Conventional Commits titles with gitmoji, short Conventional Branch names, tracker tickets (`ACME-123`) carried into titles.
- The repository's own rules come first: commitlint, GitHub rulesets (a branch ship created is renamed to fit), the gitmoji habit of its history.
- `ship check title`, `ship check branch`, `ship check signoff`, `ship types`, `ship branch`.

### Checks before the push

- The project's own checks for Node, Go, Rust, Python, PHP, Ruby, the JVM and .NET, cheapest first.
- A secret scan of the work and of every commit a push would send, with custom rules, disabled rules and accepted fingerprints.
- `ship check gates` runs the checks now, without committing or pushing; a repository can also ask for them before every commit.

### Safety net

- Byte-exact checkpoints in a private store inside `.git`, an append-only operation log, `ship undo` for local and GitHub effects (with consent), `ship log`, `ship checkpoint`, `ship gc`.
- `ship tidy` after a merge, `ship status` with the pull request's checks and reviews and the next step, `ship doctor` and `ship fix`.

### Configuration

- Almost every behaviour is a setting: rebase, merge or leave a branch before publishing, sign-off and commit signing, the remote and the base, the start-of-run tidy, drafts, label prefixes and sizes, the sections of the pull request body, reviewers, assignee and milestone, commit lengths, types, emojis and scopes, branch names, secret rules, and the interface language, colours and review screen.
- No configuration needed. JSONC files with a JSON Schema; presets (`ship-it:recommended`, `strict`, `agency`, or a file pinned in another repository), per-path overrides, contexts per client, `SHIP_*` variables, `--set`, and an organisation policy.
- `ship config get|set|unset|explain`, `ship init`.

### Stacked pull requests

- `ship stack` splits the work into layers by area, or the layers you give, and opens one pull request per layer in a native GitHub stack (a classic chain of pull requests where the server has no stacks).
- `ship` on the top layer adds a layer; `ship stack status`, `ship stack sync` after a merge (local rebase by default, so signed commits stay signed), and `ship stack merge` through GitHub's merge API, only after you confirm.
- A review screen for the layers, like the one of `ship`: reorder them, move files between them, edit their titles and branches.
- Each layer pull request gets the labels and the linked issue a single one gets, and every layer passes the GitHub rulesets before anything is pushed. `ship undo` after `ship stack sync` also puts GitHub back, with your consent.

### GitHub planning

- `ship roadmap sync`: `ROADMAP.md` becomes milestones, issues and sub-issues, and an optional GitHub Project; undoable.
- `ship sync` keeps the repository's labels in line.

### AI agents

- `ship mcp`: an MCP server whose tools plan, deliver, publish, stack, undo and read the settings, with the same checks as a human. Agents open drafts, and never undo a publication or merge.
- `ship mcp install --client claude|vscode|cursor|codex` writes the project file of each client; `--print` shows it.

### Distribution

- Binaries for Linux, macOS and Windows (amd64, arm64) with signed checksums, SBOMs and build provenance; a container image `ghcr.io/gregoiref/ship`.
- Install with one command (a script for Linux and macOS, one for Windows, both checking the checksums), Homebrew (`brew install gregoiref/tap/ship`), Scoop or `go install`.
- Licensed under the Apache License 2.0.
- English and French interface.

[Unreleased]: https://github.com/GregoireF/ship-it/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/GregoireF/ship-it/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/GregoireF/ship-it/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/GregoireF/ship-it/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/GregoireF/ship-it/releases/tag/v0.1.0
