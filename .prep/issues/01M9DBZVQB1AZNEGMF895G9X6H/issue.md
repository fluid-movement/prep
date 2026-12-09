---
title: 'The CLI adopts internal/view: view plus filters intersect, TUI default view and knowledge order'
kind: code
tags:
  - cli
---

## Requirement

The CLI combines a saved view with filters as a union (prep list --view Unresolved --state done --json returned 241 issues), while the TUI and the web UI intersect them (0 issues), and the CLI's default view and knowledge order differ from the TUI's. The CLI adopts the TUI's semantics through internal/view: a saved view combined with filters yields their intersection, and the CLI uses the TUI's default view and knowledge order. Agent-facing output of prep list and related reads changes accordingly; the prep skill and the docs describe the new meaning.

## Open questions
