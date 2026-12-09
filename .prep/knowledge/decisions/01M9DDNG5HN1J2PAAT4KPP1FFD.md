---
type: decision
title: Daemon spawn details
description: Setsid, stdin /dev/null, stdout and stderr to serve.log, cwd `/`, environment without any PREP_* variable (daemonEnv).
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/control.go
  - internal/serve/sys_*.go
---

`prep serve --port 0` is rejected as a usage error.
