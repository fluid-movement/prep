Files: internal/okf (bundle links, okf.go around 146-158 resolution rule), internal/view (knowledge order and entry-issue links from slice 1), internal/serve templates and components from slice 2. goldmark is already in the module graph through glamour; make it a direct dependency.
Review evidence: r1-B-render.md F2 (46 of 292 issues contain <placeholders> that goldmark drops as raw HTML; bundle links 404).
Decisions: /decisions/01M9DBVGV0KXCA5V8N96C1TKFZ.md, /decisions/01M553H6G1BG33JBVF28WMWSVZ.md (OKF bundle; index.md generated).

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
