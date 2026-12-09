---
type: decision
title: 'History: preamble and block events'
description: Text before the first dated event is the timeline's `Preamble`, rendered as markdown in `div.timeline-preamble`.
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/page_issue.go
  - detail_components.go
  - templates/c/timeline.html
---

An event with more than one line is rendered with `markdown` into a `div.timeline-text` (`timeEvent.Block`); single lines stay inline in a span. A log with no dated line still returns nil. Fractional seconds already parsed (RFC3339) and are now tested.
