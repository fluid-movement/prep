---
type: decision
title: 'Web UI round 2: a supervisor''s board with one-file components'
description: The web UI shows live work first (grouped by state, resolved collapsed), time and activity, glyphs, a project table, two-column detail and keyboard navigation; components are one template file and one CSS file each
date: "2026-12-09"
scope:
  - internal/serve/**
---

Orchestrator on the user's instruction (2026-12-09: research modern UX patterns, review, refine, implement without further input). From two reviews (UX research and audit; frontend architecture), the refined target is /Users/andre/coding/tooling/prep/.prep/local/design/serve-ux2/target.md (gitignored). Chosen: lists grouped by state in lifecycle order with sticky headers and done/dropped collapsed; state and priority glyphs, short IDs, relative age; an overview project table with an "Active now" strip; crumbs in the header bar; two-column detail and entry pages with a sticky properties rail; keyboard navigation (j/k, Enter, /, c, g p/i/k, ?); live affordances (header dot, row fade); one component per template file and CSS file under a reset, tokens, base, layout, components, utilities layer plan, enforced by tests. Reason: the UI showed a database (302 resolved rows burying 3 live ones) instead of a supervisor's board, and a third of the UI escaped the gallery test. Deferred: command palette, split-panel peek, update pill, density toggle, filter chips. Rejected as unfit for a read-only agent-supervision view: editing, kanban, toasts, avatars, charts.
