---
type: decision
title: Reads can lock without creating files in a project
description: 'Design review 2026-12-09. A load takes the exclusive write lock and creates .prep/local/write.lock, also in newer-schema projects, so a read-only daemon would write into projects. A no-create flag makes a read lock only an existing lock file and read unlocked when none exists. A shared reader lock with a deadline was considered and rejected as not forced: the per-project memo spaces loads one tick apart and reloads when the fingerprint moved during a load.'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/mdstore/**
---


