---
type: decision
title: 'The CLI uses internal/view: a saved view combined with filters is their intersection'
description: 'prep list and other CLI reads adopt the TUI''s semantics via internal/view: view AND filters, the TUI''s default view and knowledge order'
date: "2026-12-09"
issue: 01M9DBZVQB1AZNEGMF895G9X6H
---

User, 2026-12-09. The CLI moves onto internal/view and the TUI's semantics: a saved view combined with filters yields their intersection (today the CLI returns the union: prep list --view Unresolved --state done gave 241 issues, the TUI 0), and the CLI uses the same default view (the first saved view in config order) and the same knowledge order as the TUI and the web UI. Reason: one meaning for a view everywhere; an agent combining --view with a filter expects a narrower result, and the TUI, the web UI and the CLI should not drift. This changes agent-facing output of prep list and related reads; the skill and docs describe the new meaning.
