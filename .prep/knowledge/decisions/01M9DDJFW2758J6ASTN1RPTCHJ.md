---
type: decision
title: Sections carry the bundle path they are written in
description: '`view.Section` gained `Base`: an entry''s own path for record sections and "/" otherwise.'
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/view/detail.go
---

`view.Detail` gained `Knowledge`, the entries from `t.IssueEntries(id)` in that order. The TUI ignores both fields.
