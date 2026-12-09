---
type: decision
title: Parsed filter handed to view.Rows
description: Added `Query.Match *domain.Filter`, used instead of the `Filter` text when set.
date: "2026-12-09"
issue: 01M9DBZVQB1AZNEGMF895G9X6H
scope:
  - internal/view/rows.go
  - internal/cli/read.go
---

The CLI parses its args with domain.ParseFilter (strict, keeps values with spaces and rejects bare words as before). Re-splitting them through ParseFilterText would change both.
