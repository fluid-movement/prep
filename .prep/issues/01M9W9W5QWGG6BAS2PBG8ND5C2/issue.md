---
title: 'Implement release gates: just release CI check, Linux vet in just ci, release.yml CI check, AGENTS.md push rule'
kind: code
tags:
  - release
  - ci
priority: high
---

Implement the decision 01M9W9W26ERFYF06AT9J55Y9DF (stay on main, gate releases on green CI).

Scope: justfile (`release`, `ci`), .github/workflows/release.yml, AGENTS.md. Out of scope: the orchestrate skill in ~/.claude/skills and the hook rules text (handled separately).

- `just release <version>`: refuse unless HEAD is pushed (origin has it) and the latest `ci` workflow run for HEAD's SHA concluded success (`gh run list --workflow ci --commit <sha> --json status,conclusion`); in progress, failed or missing runs refuse with a clear message; no override.
- `just ci` additionally runs `GOOS=linux go vet ./...` and compiles every package's tests for linux (`GOOS=linux go test -c -o /dev/null` per package, e.g. via `go list`).
- release.yml: before the tests, fail with a clear message unless the `ci` run for the tagged SHA succeeded (poll briefly if in progress; needs `actions: read`). Keep the test step.
- AGENTS.md: next to "Commit straight to main", add that after pushing, the committer checks `gh run list` and fixes a red main before other work.

## Open questions
