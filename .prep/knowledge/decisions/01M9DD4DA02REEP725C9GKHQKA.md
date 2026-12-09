---
type: decision
title: Hidden command is dispatched in Main, outside the command table
description: '`serve` is handled before `resolveProject`, like `hook`, because it serves every registered project and must work outside one.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/cli/cli.go
  - internal/cli/serve.go
---

It is not in `commands`, so help lists nothing and no table-driven test sees it. Only `run` exists; anything else is a usage error. The `--port` range is 0-65535, and 0 means a free port (used by tests).
