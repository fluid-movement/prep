---
type: decision
title: Copy the criteria slice before expanding aliases in reach
description: '`reach` set `crit := is.Criteria` and then wrote `crit[i] = p.Expand(...)`, writing into the backing array of the spec that the matrix runner shares across parallel run goroutines through `Case.Resolved()`.'
date: "2026-12-09"
issue: 01M9DVQ731KQ0W6W14W9A3V9SJ
scope:
  - internal/eval/fixture/build.go
---

The slice is now copied with `append([]string(nil), is.Criteria...)`.
