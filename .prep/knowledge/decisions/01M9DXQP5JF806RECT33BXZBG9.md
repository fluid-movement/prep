---
type: decision
title: Dead-CSS test
description: A small CSS scanner (`cssParts`) splits rules and nested rules into preludes and declarations.
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/enforce_test.go
---

Every `.class` must appear in a `class="..."` of `templates/*.html` or `templates/c/*.html`, or as a quoted word in `static/js/prep-*.js`. The JS fallback covers `copy-live` and `keys-help`, which scripts create. Every `[data-c="x"]` must be emitted by a template.
