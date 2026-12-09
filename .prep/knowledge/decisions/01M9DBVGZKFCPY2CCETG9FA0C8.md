---
type: decision
title: The registry has a read-only listing and one main-checkout rule
description: 'Design review 2026-12-09. projects.List prunes and saves the registry and runs three git processes per project; a daemon reading it every few seconds would write the registry and race CLI touches. projects.Scan reads the registry file without pruning, saving or running git, and detects a linked worktree by <root>/.git being a file. projects.Main is the one rule for which roots to show: hide linked worktrees, keep each separate clone; the TUI and prep serve both use it (List never set Worktree, so the TUI''s worktree filter did nothing). prep serve keys projects by permanent ID, adding a short root hash only when clones share an ID, and r-<roothash> for projects without an ID.'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/projects/**
---


