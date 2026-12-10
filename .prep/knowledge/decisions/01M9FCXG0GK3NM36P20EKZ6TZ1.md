---
type: decision
title: One empty-state component, data built in Go
description: c-empty (data-c="empty") takes empty{Title, Text, Action *crumb} and draws its own muted ring SVG so pages without the glyph sprite can use it.
date: "2026-12-10"
issue: 01M9FBMP5J7V23VMM1BK8ACZVX
scope:
  - internal/serve/empty.go
  - internal/serve/templates/c/empty.html
  - internal/serve/static/css/components/empty.css
---

Constructors in empty.go: notFoundPage.Empty(), overviewPage.ActiveEmpty(), overviewPage.NoProjects(), projectPage.Empty().
