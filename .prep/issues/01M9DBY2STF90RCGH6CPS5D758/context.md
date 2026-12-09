New: internal/serve (server, routes, templates, assets with go:embed, design system CSS, custom elements), a thin serve subcommand in internal/cli (only run in this slice; hide it from help until slice 5). Vendor no third-party script yet (idiomorph arrives with live updates).
Uses: internal/view and projects.Scan/Main (dependency), internal/palette, mdstore with the new no-create flag (internal/mdstore/lock.go:20-32 creates the lock file today), domain.Load.
Frontend rules: requirements.md item 16 and proposal-r3 "Frontend code": no framework, ES modules, modern CSS (nesting, logical properties, container queries, :has(), color-mix() or relative colors), no vendor prefixes, templates compose named components.
Decisions: /decisions/01M9DBVGV0KXCA5V8N96C1TKFZ.md (frontend), /decisions/01M9DBVH47YAE42YBTF9FBEFFG.md (no-create lock), /decisions/01M9DBVGZKFCPY2CCETG9FA0C8.md (project keys), /decisions/01M553GSKQBN4KWHTFD2XXS8MY.md and /decisions/01M553GPER1G2HMB765BZ80CQ9.md (palette tokens only).
Review evidence: r1-B-render.md (F4, F7, F8), r1-D-live.md (F2: lock file creation).

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
