---
title: Should the CLI combine a saved view with filters like the TUI (intersection)?
kind: decision
tags:
  - cli
---

The CLI combines a saved view with filters as a union (prep list --view Unresolved --state done --json returned 241 issues), while the TUI intersects them (0 issues), and the CLI's default view and knowledge order differ from the TUI's. The web UI follows the TUI (internal/view, /decisions/01M9DBVGP7ZPCSSHQ59T5Y7AP8.md). Decide whether the CLI moves onto internal/view too, which changes agent-facing output.

## Open questions

- Should the CLI adopt the TUI's semantics (and internal/view), or keep its own for agents? Evidence: /Users/andre/coding/tooling/prep/.prep/local/design/serve/r1-D-render.md F3, r1-B-render.md F1.
