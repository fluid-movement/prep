---
type: decision
title: Raw HTML is escaped by overriding goldmark's raw HTML and HTML block renderers
description: goldmark's default drops raw HTML as `<!-- raw HTML omitted -->`, which hides `<id>` placeholders in records.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/markdown.go
---

The custom renderer writes the source text escaped instead. The override is registered at priority 0: goldmark's HTML renderer is at 1000, and in this goldmark version a lower priority registers later and wins (a value of 2000 was tried and did not take effect).
