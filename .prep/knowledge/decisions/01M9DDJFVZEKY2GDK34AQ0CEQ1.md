---
type: decision
title: The knowledge list shows decisions and findings only, in view.KnowledgePaths order
description: The list uses filter `--type decision,finding` with showSuperseded false, as the brief asks.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/knowledge.go
---

This departs from the TUI's default, which lists every entry type. Superseded entries are left out, as in the TUI default. There is no toggle yet.
