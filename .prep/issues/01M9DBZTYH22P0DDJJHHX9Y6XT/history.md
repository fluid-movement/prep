- 2026-12-09T12:28:30Z claude-code: orchestrate: impl haiku, check gate-only, wt ../prep-wt/x6xt (base feature/serve)

- 2026-12-09T12:31:11Z claude-code: Implemented, ready for check: The TUI now numbers each reload and drops any load result older than the newest one applied, so an overlapping older load cannot replace a newer tree. Changes in internal/tui/app.go and internal/tui/app_test.go.

- 2026-12-09T12:32:27Z claude-code: gate 0e6445b: vet+test ok, check 0 errors, fmt ok; separate check skipped (economy)
