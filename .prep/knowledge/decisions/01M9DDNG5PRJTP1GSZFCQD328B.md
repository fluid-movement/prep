---
type: decision
title: Help lists one `serve` line; `run` stays hidden
description: A command-table entry `serve [--port N] | stop | status | open` shows in help.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/cli/cli.go
  - internal/cli/serve.go
---

Main still dispatches serve before resolveProject, so the table entry's run is never reached. docs/serve.md is a new page linked from docs/index.md and the README table.
