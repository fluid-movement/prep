---
type: decision
title: Copy label is set by JS, not the template
description: c-copy only receives the ID string and cannot see the title without a new template func (pages.go) and edits to every call site.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-copy.js
  - internal/serve/templates/c/copy.html
---

`labelCopies` sets "Copy ID of <title>" from the row's `.row-title` (or `main h1`). prep-live re-runs it after every morph, so the server's generic "Copy ID" never sticks. The server markup still says "Copy ID".
