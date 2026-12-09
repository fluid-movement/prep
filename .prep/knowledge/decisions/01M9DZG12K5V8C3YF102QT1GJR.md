---
type: decision
title: rowData.Label became Project; Description removed
description: The only live use of Label was the project name on the overview's Active strip, a different meaning from a relation label (CR 6).
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/components.go
  - templates/c/row.html
---

It is now `Project`, class `row-project`. Knowledge lines use knowEntry/c-entry only.
