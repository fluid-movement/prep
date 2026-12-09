---
type: decision
title: Record headings are demoted one level
description: A knowledge or issue body containing `# X` rendered an `h1` inside `.prose`.
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/markdown.go
---

The structure test would otherwise only pass on fixtures without headings. Headings from records now render one level lower, capped at h6, through a goldmark heading renderer.
