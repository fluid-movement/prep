---
type: decision
title: Status is the lock plus serve.json; "already running" needs an answer
description: A daemon counts as running while the lock is held.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/control.go
---

`prep serve` keeps it only if serve.json matches build and port and /_prep/status (1 s) returns the same pid and build; otherwise it stops it and spawns. Lock held but serve.json missing (daemon still starting): start, stop and status wait up to StartWait (3 s) for it. `status` itself prints "starting up" without waiting.
