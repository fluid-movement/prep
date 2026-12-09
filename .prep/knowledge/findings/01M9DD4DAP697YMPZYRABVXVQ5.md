---
type: finding
title: 'Benchmark: rendering prep''s own issue list'
description: '`BenchmarkRenderIssueList` (internal/serve/serve_test.go) loads the worktree''s `../../.prep` once (303 issues at the time), then times `view.Rows` plus row building plus template render per iteration.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
---

About 2.1-2.2 ms/op, 2.1 MB and 30.5k allocations, on an Apple M5. That is far under the 100 ms limit. The benchmark reads the worktree's `.prep` and creates nothing in it. It skips if `.prep` is not loadable.
