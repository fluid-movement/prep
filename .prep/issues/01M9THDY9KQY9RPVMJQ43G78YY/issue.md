---
title: 'Keep main releasable: choose a branch flow and gate releases on green CI'
kind: decision
tags:
  - release
  - ci
  - workflow
priority: high
---

v0.5.0 was tagged and pushed with a red CI: main had been failing on Linux since at least 19d26c9 (the test guard needs temp HOME/XDG, and a darwin-only syscall in a serve test) and nobody noticed, because work is committed straight to main (AGENTS.md) and only run locally on macOS. The release workflow failed at its test step, so the tag has no release (fixed forward as v0.5.1, issue 01M9TH89PMZ22RXGBR9DM9H0HG).

Decision (settled with the user): stay on main and add guards; no PRs, no git flow. GitHub tag rulesets cannot require status checks, so the gates are:

1. `just release <version>` refuses unless HEAD is pushed and the latest `ci` run on HEAD's SHA succeeded (`gh run list --commit`); no override flag; a run still in progress is reported and refused.
2. `just ci` also vets and compiles tests for Linux (`GOOS=linux go vet ./...` and `GOOS=linux go test -c` per package).
3. release.yml fails early with a clear message when the `ci` run on the tagged SHA is not green, before publishing; its test step stays as the last backstop.
4. After every push, check `gh run list`; a red main is fixed before other work. Written in AGENTS.md (alongside "commit straight to main") and made a hard step in the orchestrate finish.

## Open questions
