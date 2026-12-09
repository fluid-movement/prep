---
type: decision
title: The log is appended by the parent and truncated by the daemon
description: The parent opens serve.log with O_APPEND and never truncates it.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/control.go
  - internal/serve/daemon.go
---

The daemon truncates it after taking the lock, so a losing start cannot wipe the winner's log.
