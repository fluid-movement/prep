---
type: decision
title: A detail page has no rows
description: A page with the properties rail (`[data-c="rail"]`) counts as having no rows, although the entry page's "Records" list carries entry ids.
date: "2026-12-09"
issue: 01M9DY8PJWQVQ4J64JRM93X6SY
scope:
  - internal/serve/static/js/prep-rows.js
---

This keeps arrows scrolling and `c` copying the page ID on issue and entry pages. The cost is that j/k does nothing on the entry page's linked records.
