---
type: decision
title: Group element ids are group-<state>, not g-<state>
description: 'The new id-uniqueness test found that `g-open`, `g-done` and others were used twice per page: the group section and the glyph sprite''s `<symbol id="g-...">`.'
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/components.go
  - board_test.go
---

Renamed the groups. The gallery now builds the detail cells (rail, checklist, timeline, entries) per theme, with an IDSuffix on the checklist and timeline headings, so each page has unique ids.
