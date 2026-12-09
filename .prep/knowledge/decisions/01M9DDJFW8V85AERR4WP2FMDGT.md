---
type: decision
title: Tables align through the align attribute, not inline style
description: goldmark's default writes alignment as `style="text-align:..."`, which breaks the no-inline-styles rule.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/markdown.go
---

The table option `TableCellAlignAttribute` is used instead. GFM's table extension is set up by hand, because enabling `extension.GFM` would register the table extension twice.
