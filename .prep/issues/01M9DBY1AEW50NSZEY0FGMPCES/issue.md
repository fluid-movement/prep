---
title: Shared view package and read-only project listing
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
tags:
  - serve
---

What every prep screen shows is computed in one place with the TUI's semantics, so the TUI and the coming web UI (prep serve) cannot drift: issue rows with their tree context rows, saved views combined with filters as an intersection, the default view (the first saved view in config order), knowledge ordering, links between knowledge entries and issues, and an issue's detail. The TUI behaves exactly as before.

The project registry can be read without changing it and without running git, and there is one rule for which checkouts to show: linked worktrees are hidden, each separate clone is shown. The TUI uses that rule, which fixes today's bug where its worktree filter never applies because projects.List never sets the worktree flag. prep projects and the CLI keep their current behaviour.

## Open questions
