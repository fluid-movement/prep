---
type: decision
title: No-create lock is a Store field, applied to reads only
description: '`Store.NoCreateLock` makes `lock(false)` (Load, LoadConfig) open only an existing `.prep/local/write.lock` and flock it.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/mdstore/lock.go
  - internal/mdstore/store.go
---

With no lock file it returns no unlock and reads unlocked. `Hold` and `Apply` still create the lock, so a writer using the flag is unchanged.
