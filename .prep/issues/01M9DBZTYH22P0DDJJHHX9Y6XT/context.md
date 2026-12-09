Code: internal/tui/app.go around 318-325 and 637-638 apply each load result unconditionally. Found in the serve design review: r1-D-live.md (requirement questions). The earlier live-refresh finding /findings/01M54VQCG16VEHFS56CGCZGP4V.md named this as an unconfirmed risk.

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
