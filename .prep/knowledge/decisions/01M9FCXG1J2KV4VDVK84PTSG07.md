---
type: decision
title: The project table is compact; per-project running lists removed
description: max-inline-size --table-max (60rem), no row rules, --group-height header at --text-xs 500, --row-height rows, hover --row-hover, numeric columns right-aligned tabular.
date: "2026-12-10"
issue: 01M9FBMP5J7V23VMM1BK8ACZVX
scope:
  - internal/serve/static/css/components/table.css
  - internal/serve/static/css/components/table-bar.css
  - internal/serve/page_overview.go
---

The bar is inline (8rem, --dot-size tall) followed by "N done · N open"; the legend is gone; tableBar has done and open counts (open = open, defined, ready). The per-project running issue lines are dropped (Active now lists them), removing projectRow.Running, More and titleLink.
