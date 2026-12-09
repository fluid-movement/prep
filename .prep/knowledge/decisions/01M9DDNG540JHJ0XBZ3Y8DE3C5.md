---
type: decision
title: A starting daemon retries its lock for 400 ms
description: Status, stop and start probe the lock by taking it for an instant.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/daemon.go
---

Without a retry, a probe racing a starting daemon would make it exit as the loser although no other daemon exists. Two real concurrent starts still resolve to one daemon: the loser's retry window ends and it exits.
