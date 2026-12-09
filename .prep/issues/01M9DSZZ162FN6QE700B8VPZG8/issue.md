---
title: 'Web UI page frame: one width rule and one layout frame for every page'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
tags:
  - serve
  - design
---

## Requirement

Every prep serve page uses one layout frame, so width, header, breadcrumb and title block are defined once and a fix happens in one place (user, design review 2026-12-09). Pages fill the window up to one page-width token, never shrink to their content, and prose keeps a readable line length. The look is a dense, calm developer tool (Linear, GitHub issue list).

## Open questions
