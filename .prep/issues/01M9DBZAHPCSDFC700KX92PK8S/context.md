Hook points: internal/cli/update.go around 57-60 (exec of the new binary's setup --refresh) and the justfile install recipe. internal/update stays standard-library only. Windows is not supported.
Evidence: r1-B-lifecycle.md F4, F7; r1-D-lifecycle.md F6.
Decision: /decisions/01M9DBVH8QFM3MTE3AXE5HE13M.md.

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
