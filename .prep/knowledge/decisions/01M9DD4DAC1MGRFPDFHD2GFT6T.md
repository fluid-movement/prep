---
type: decision
title: Project keys come from the registry's recorded ID
description: The key is the ID, `<ID>-<6 hex of sha256(root)>` for every clone sharing an ID among the shown (Main) projects, and `r-<6 hex>` without an ID.
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/projects.go
---

A missing root gives a 404 page (`not found at <root>`). A missing `.prep`, or a newer schema, gives a 200 page with the error text. In the overview, the failing project's card shows its error.
