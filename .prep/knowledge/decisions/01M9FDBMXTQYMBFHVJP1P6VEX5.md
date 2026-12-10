---
type: decision
title: Merge resolutions with C and D
description: The row uses neither c-badge nor c-prop (kind is plain text, state and priority are glyphs).
date: "2026-12-10"
issue: 01M9FBME0M7SB74ZEZBQ7M3AT8
scope:
  - internal/serve/templates/c/row.html
  - internal/serve/static/css/tokens.css
  - internal/serve/enforce_test.go
---

gallery.html keeps C's meta and records cells. utilities.css keeps only .subtle. tokens.css drops --entry-glyph, --filter-min, --row-main-basis and --mark-text. awaitingRound4 keeps only --p-subtle and --p-selection.
