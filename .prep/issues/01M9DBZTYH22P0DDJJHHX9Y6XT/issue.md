---
title: TUI can apply an older load after a newer one
kind: code
tags:
  - tui
---

When two reloads overlap, the TUI applies every load result in the order the loads finish, so an older tree can replace a newer one on screen until the next change. The TUI always shows the newest load.

## Open questions
