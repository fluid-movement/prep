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

Decide how to prevent this. The user said the flow is open: git flow, GitHub flow (short branches, PRs, required checks), or something lighter.

Options to weigh:
1. GitHub flow: work on branches, merge by PR with CI required; main is always green and releasable. Cost: PR overhead for a solo project with agents, worktrees already in use by orchestrate.
2. Stay on main, add guards: `just release` refuses unless the latest CI run on HEAD succeeded (gh run list); a push hook or the orchestrator's finish step checks `gh run list` after each push; a Linux build in the local gate (GOOS=linux go vet ./... and test -c) in `just ci`.
3. Git flow (develop and release branches): heavier than the project needs.

To settle with the user, then record the decision and open issues for what it requires (workflow rules text, justfile, AGENTS.md "Commit straight to main").

## Open questions
