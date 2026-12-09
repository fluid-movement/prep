---
type: decision
title: Windows
description: '`serve.Supported` is a per-platform constant.'
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/sys_windows.go
  - internal/cli/serve.go
---

cmdServe returns E_IO "prep serve is not supported on Windows" (exit 1) when it is false. `GOOS=windows go vet ./internal/...` is clean.
