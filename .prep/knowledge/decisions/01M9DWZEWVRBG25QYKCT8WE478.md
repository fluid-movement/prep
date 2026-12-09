---
type: decision
title: Grouped is the default layout; tree is `?tree=1`
description: Criterion 3 says tree mode keeps grouping off, so grouping needs a non-tree mode.
date: "2026-12-09"
issue: 01M9DW4RS7N9KP6KGNJAG1KZB3
scope:
  - internal/serve/page_project.go
  - internal/serve/templates/c/filter.html
---

The old default was tree and `?flat=1` the alternative. I made grouped the default and replaced `flat` by `tree=1` (toggle labels "Show as tree" / "Group by state"; the filter form carries `tree`). `?flat=1` is now ignored (renders grouped). Existing tests were updated to the new params.
