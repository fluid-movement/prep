---
type: decision
title: Lock helper is internal/flock with Lock and TryLock
description: mdstore's lockFileHandle moved into the new package (unix flock, windows LockFileEx).
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/flock/**
  - internal/mdstore/lock.go
---

mdstore now calls flock.Lock. TryLock is new: the daemon takes its lock non-blocking, and status, stop and start probe the lock by trying it.
