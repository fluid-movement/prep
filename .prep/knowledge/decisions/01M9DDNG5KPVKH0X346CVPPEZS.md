---
type: decision
title: Server.serve split out of Run, shutdown falls back to Close
description: '`Run` now listens and calls `Server.serve`; RunDaemon listens, writes serve.json, then calls `serve`.'
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/serve.go
---

Shutdown gives open connections 1 s (shutdownGrace), then closes them, so SIGTERM ends within a deadline even with streams open. The port-taken error is a domain E_CONFLICT built in `listen`. The `/_prep/status` route and `Config.Version` were added to serve.go (minimal edits for the parallel agents' merge).
