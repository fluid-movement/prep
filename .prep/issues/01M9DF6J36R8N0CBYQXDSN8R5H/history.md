- 2026-12-09T13:35:24Z claude-code: measured (haiku agent, 2026-12-09): setup --refresh 4.97 s wall in the dev path, no network; ~7 serial harness CLI calls at ~0.5 s each, Install repeats the plugin list calls Installed already made (claudecode.go:118, codex.go:125/131); nothing printed until the end (setup.go:157-171, cli/setup.go:155-190). Long stall not reproduced; the user run overlapped heavy go test runs. Fix options: a progress line per harness; reuse the Installed listing in Install (~1.5 s).

- 2026-12-09T16:26:19Z claude-code: daemon stop observed again: daemons started from the Claude Code Bash tool were later shut down gracefully (serve.json removed, empty log); the user-started daemon survived. Likely the harness cleaning up tool-spawned processes, not prep; confirm by a user-started daemon staying up

- 2026-12-09T16:55:32Z edited by claude-code: requirement

- 2026-12-09T16:55:39Z claude-code: orchestrate: impl haiku, check gate-only, wt ../prep-wt/r5h

- 2026-12-09T17:01:14Z claude-code: Implemented, ready for check: `prep setup --refresh` now prints `<name>: refreshing...` for each chosen harness before its harness CLI calls, and the Claude Code and Codex harnesses reuse the plugin listing that `Installed` read instead of listing again.

- 2026-12-09T17:02:36Z claude-code: gate d44df4a: vet+test ok, check 0 errors, fmt ok; separate check skipped (economy)
