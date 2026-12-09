- 2026-12-09T12:24:15Z claude-code: orchestrate: impl sonnet, check sonnet, wt ../prep-wt/fces (base feature/serve)

- 2026-12-09T12:29:01Z claude-code: Implemented, ready for check: Added `internal/view` (rows with context flag and depth, view plus filter as intersection, default view, knowledge order, entry-issue links, issue detail) and moved the TUI onto it. Added `projects.Scan` and `projects.Main`, and made `projects.List` set `Worktree`. All changes are uncommitted in /Users/andre/coding/tooling/prep-wt/fces.

- 2026-12-09T12:29:01Z claude-code: Problems: - Knowledge entries describing the changed behaviour are not updated: the brief forbids touching `.prep`. The orchestrator should record the new `internal/view`, `projects.Scan`/`Main` and the test guard. - Checks run: `go vet ./...`, gofmt, and tests for `internal/projects`, `userconfig`, `view`, `tui/...` and `cli/...` with temp HOME/XDG dirs. All pass. `go list -deps ./internal/view` shows only internal/domain from this module. I did not run the full `go test ./...` or the mutations. I reasoned that the "union" mutation fails `TestViewAndFilterIntersect`, but did not execute it.

- 2026-12-09T12:30:49Z claude-code: gate a03d8af: go vet+test ok, prep check 0 errors, fmt --check ok; check waived by user (economy), orchestrator reviewed diff
