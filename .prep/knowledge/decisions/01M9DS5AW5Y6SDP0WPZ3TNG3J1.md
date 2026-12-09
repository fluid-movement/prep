---
type: decision
title: Superseded knowledge entries stay behind current ones in the CLI list
description: The list is sorted with view.SortKnowledge, then stably partitioned so superseded entries come last.
date: "2026-12-09"
issue: 01M9DBZVQB1AZNEGMF895G9X6H
scope:
  - internal/cli/knowread.go
---

The existing bounded text list (30 newest) relied on that, and the TUI hides superseded entries by default. Order among non-superseded entries is exactly view's. JSON `knowledge list` is now sorted the same way (it was in path order).
