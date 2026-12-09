---
type: decision
title: List URL parameters
description: '`?view=<name>` (default: the first saved view, via `view.DefaultView`), `?q=<filter text>` (intersected by `view.Rows`), `?flat=1` (tree is the default).'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/pages.go
---

Rows are built only from `view.Rows` and the domain's state, stale, blocked and progress, so the page and the TUI agree. A bad filter shows an alert and no rows.
