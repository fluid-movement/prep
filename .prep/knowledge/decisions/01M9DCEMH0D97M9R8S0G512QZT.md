---
type: decision
title: view.Rows returns Depth, the TUI draws the prefixes
description: '`ui.TreePrefixes` is TUI drawing code, so view cannot own it.'
date: "2026-12-09"
issue: 01M9DBY1AEW50NSZEY0FGMPCES
scope:
  - internal/view/*.go
  - internal/tui/app.go
---

`Row{ID, Context, Depth}` carries the depth and `buildTab` turns depths into prefixes. A filter error still returns `Count` (the view's own count), as the old buildTab did.
