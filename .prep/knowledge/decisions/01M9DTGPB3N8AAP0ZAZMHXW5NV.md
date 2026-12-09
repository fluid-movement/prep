---
type: decision
title: One row template for issues and entries
description: '`c-entry` is removed.'
date: "2026-12-09"
issue: 01M9DSZZA2TEF56RY4FRXZD96X
scope:
  - internal/serve/templates/components.html
  - internal/serve/pages.go
  - internal/serve/knowledge.go
---

`entryRow` is now an alias of `rowData`, extended with `Label`, `Description` and `Preview`. Entries render without an `id` attribute and without a copy action; issue rows keep `id` equal to the issue ID, so morphing and the `<li class="row" id=` test regex are unchanged.
