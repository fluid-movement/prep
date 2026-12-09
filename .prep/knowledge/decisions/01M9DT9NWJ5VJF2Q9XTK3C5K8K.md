---
type: decision
title: The width tests
description: TestEveryPageUsesTheSharedFrame renders overview, project, issue, knowledge list, entry, not-found (two routes) and the gallery.
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/serve_test.go
---

TestOnlyTheFrameSetsThePageWidth is the grep test: `--page-max` is defined once in tokens.css, used once in base.css (the frame rule) and nowhere else; components.css and utilities.css contain no max-inline-size, max-width or --measure; templates contain none of those or page-max; base.css has the `prep-live` and frame rules. live_test.go's check for `<main class="page">` was changed to `<main class="frame page"`.
