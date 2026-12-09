---
type: decision
title: IssueDetail is structured, sections are markdown
description: '`view.Detail` holds the facts (state, kind, priority, stale, blocked, child progress, tags) and ordered `Section{Title, Body}` with empty ones dropped.'
date: "2026-12-09"
issue: 01M9DBY1AEW50NSZEY0FGMPCES
scope:
  - internal/view/detail.go
  - internal/tui/detail.go
---

The TUI still builds its markdown and the `[text](path)` rewrite, since those are terminal concerns. Output is byte-identical.
