---
type: decision
title: The daemon removes a stale serve.json after taking the lock
description: A SIGKILLed daemon leaves serve.json behind.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/daemon.go
---

Stop also removes it after a kill. A test shows `stop` never signals the pid of a stale file when the lock is free.
