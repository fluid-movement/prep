Design: proposal-r3 "Live path", invariants I3-I5. Concepts: memo per project (mutex; pre-load fingerprint; data; last error), one goroutine per stream; cached directory list of .prep/ minus local/ stat'ed per tick, changed directories re-listed; cached file list (mtime, size) every 5 s. No fsnotify in serve; no settle wait; no discard rule.
Evidence: r1-B-live.md (F1 folds, F2 freeze under sustained writes, F3 sources for v2), r1-D-live.md (measured costs: cached dir stats about 1 ms for 550 dirs; full walk 16-20 ms), r2-C.md F2 (probe: back-to-back loads starved writers up to 1.36 s; a gap fixes it).
Vendor idiomorph (0BSD) under internal/serve assets with its license; CSP stays script-src 'self'.
Decisions: /decisions/01M9DBVGHJ2DSP3PXXAHFKXDG4.md (polling visible routes), /decisions/01M9DBVGV0KXCA5V8N96C1TKFZ.md (frontend), /decisions/01M553H0SGENY1GNWTK6AHSXHG.md (a detection error means reload everything).

Design documents (absolute paths; gitignored, so read them from the main checkout, not a worktree):
- Requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md
- Final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md (this issue is one of its slices)
- Rejected ideas and answered challenges: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md
- Review reports with probes and measurements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-*.md, /Users/andre/coding/tooling/prep/.prep/local/design/serve/r2-*.md
