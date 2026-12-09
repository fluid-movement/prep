---
title: 'Web UI foundation: one file per component, layout layer, page view models'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
tags:
  - serve
  - design
---

## Requirement

The web UI's frontend is a component system that several implementers can extend in parallel without conflicts: each component is one template file and one CSS file under a reset, tokens, base, layout, components, utilities layer plan; view models live per page; crumbs are data built in Go. Pages look and behave as before, except that a failed project card no longer gets the error border.

## Open questions
