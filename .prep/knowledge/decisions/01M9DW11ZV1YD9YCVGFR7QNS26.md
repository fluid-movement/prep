---
type: decision
title: Refresh announces harnesses by calling Refresh once per harness from the CLI
description: The CLI loops over the chosen harnesses and calls `setup.Refresh([]string{name}, Version)` for each, printing the progress line first (text mode only).
date: "2026-12-09"
issue: 01M9DF6J36R8N0CBYQXDSN8R5H
scope:
  - internal/cli/setup.go
---

`setup.Refresh`'s signature and behaviour are unchanged, so the setup package needs no progress callback. Result lines are still printed together after all harnesses.
