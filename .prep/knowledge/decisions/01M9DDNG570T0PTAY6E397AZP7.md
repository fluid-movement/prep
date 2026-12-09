---
type: decision
title: Child exit codes carry the outcome
description: '`serve run` exits 0 when it lost the lock (it logs a line), 3 (E_CONFLICT) when the port is taken, 1 otherwise.'
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/control.go
  - internal/cli/serve.go
---

The parent reads the code. On 0 it waits for the winner's serve.json and reports its URL, so two racing `prep serve` both succeed. On 3 it prints the log tail and returns E_CONFLICT with next step `prep serve --port <other port>`.
