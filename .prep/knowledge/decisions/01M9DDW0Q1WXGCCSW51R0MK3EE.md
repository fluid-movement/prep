---
type: decision
title: Stream render reads the memo without polling
description: '`s.read(w, root)` is used by `overview` and `lookup`.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
scope:
  - internal/serve/pages.go
  - internal/serve/live.go
---

When `w` is the stream's buffer writer it returns what the memo holds, because a forced poll and load during the render would defeat the load spacing (the memo test caught this). Ordinary page requests use `snapshot`: forced poll, no spacing, so pages are always fresh. Handlers of the parallel agents that call `s.snapshot(root)` directly instead of `lookup` or `read` would load on every stream render, which is correct but not rate limited; they should use `s.read(w, root)`.
