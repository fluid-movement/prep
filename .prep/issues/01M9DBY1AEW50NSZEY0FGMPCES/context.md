Files: internal/tui/app.go (buildTab around lines 455-575: tabs, views, filters, context rows), internal/tui/knowledge.go (ordering around 51-80), internal/tui/detail.go, internal/tui/projects.go:38-44 (worktree filter), internal/projects/projects.go (List 174-205 prunes and saves; load/save; Describe 223 runs git; key()), internal/cli/read.go (summary rows; the CLI keeps its own read code and semantics in this issue).
Keep: TUI behaviour and goldens; the CLI's output; import boundaries (/decisions/01M553GCYNM2G74P1EPRWMWNZF.md); domain owns lifecycle rules and sort (/decisions/01M553GCE2DPCBX7W1MVHAZHSK.md, /decisions/01M48HBFHSXZ7NGY59V20C1ZHD.md).
Decisions: /decisions/01M9DBVGP7ZPCSSHQ59T5Y7AP8.md (internal/view, TUI semantics), /decisions/01M9DBVGZKFCPY2CCETG9FA0C8.md (Scan and Main).
Review evidence: r1-D-render.md (F1-F3, F8: where TUI and CLI differ, List never sets Worktree), r1-B-render.md (F1).

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
