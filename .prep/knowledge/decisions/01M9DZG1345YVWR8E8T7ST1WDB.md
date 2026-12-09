---
type: decision
title: Detail title moved into the main column
description: Pages with `pageDef.HeadInContent` (issue, entry) render the title block (`page-head` template) at the top of `.detail-main` instead of above the grid, so on wide screens the title and the rail start on one line.
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/pages.go
  - templates/layout.html
  - issue.html
  - entry.html
---

The meta line and the failed banner follow the title inside the main column, so the narrow order is unchanged (title, meta, content, rail).
