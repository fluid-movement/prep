---
type: decision
title: Rail groups, records and gallery objects carry stable ids
description: Rail groups carry an ID (fold id rail-children-more and so on); records use anchorID(path) (k-<hash>); gallery ids get a theme suffix.
date: "2026-12-10"
issue: 01M9FBMP12R34Z3K1HY558PVE6
scope:
  - internal/serve/page_issue.go
  - internal/serve/page_entry.go
  - internal/serve/gallery.go
  - internal/serve/templates/c/rail.html
  - internal/serve/templates/c/records.html
---


