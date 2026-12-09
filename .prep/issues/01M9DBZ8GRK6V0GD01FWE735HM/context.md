Design: proposal-r3 "Protocols" (prep serve, stop, status, open, run) and invariants I1, I2. State dir: extract projects.Path's XDG logic as StateDir(). Lock helper: lift mdstore's lockFileHandle (internal/mdstore/lock_unix.go:11) into a small shared package. CLI contract: errors {ok:false,error:{code,message,next}}, exit codes 1/2/3 (internal/cli/cli.go); dispatch serve before resolveProject like hook (cli.go around 166, 229). userconfig is strict (KnownFields), so no config key for the port.
Evidence: r1-B-lifecycle.md (F1-F3, F5, F6; probes: setsid child survives pty close; macOS lets 127.0.0.1:P bind while *:P is held), r1-D-lifecycle.md (F1-F5, F9), r2-C.md F1 and F5 (stop by signal, no token; no readiness pipe).
Decisions: /decisions/01M9DBVGCXM5Z7GEQ26CJ254S3.md, /decisions/01M9D8SMG17WBHW7XQGEJRR5PQ.md.

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
