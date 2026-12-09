---
type: decision
title: Atomic-write test uses a hard link, not a reader race
description: TestWriteFileReplacesByRename hard-links the record, rewrites it with writeFile, and checks the link still holds the old content.
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/mdstore/write.go
---

A rename-based write passes; an in-place write fails deterministically. A timing-based concurrent-reader test would be flaky, so it was not used.
