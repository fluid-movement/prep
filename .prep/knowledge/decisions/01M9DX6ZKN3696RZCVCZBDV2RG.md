---
type: decision
title: Rail, checklist, timeline and entry line are new components in their own files
description: Each has one template, one CSS file and a gallery cell.
date: "2026-12-09"
issue: 01M9DW4S3NHKZQF4S9YGAJX4ZX
scope:
  - internal/serve/templates/c/rail.html
  - checklist.html
  - timeline.html
  - entry.html; internal/serve/static/css/components/rail.css
  - checklist.css
  - timeline.css
  - entry.css; internal/serve/detail_components.go
---

The knowledge line is c-entry (data-c="entry"), not c-row, because c-row cannot show a kind glyph, an age and a one-line description without changing the list's component.
