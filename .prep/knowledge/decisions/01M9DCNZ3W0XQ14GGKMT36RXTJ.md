---
type: decision
title: Watcher test uses channel length and a sleep
description: TestQueuedTreeReportSurvivesLocalCoalescing waits until the channel holds the queued Tree report (`len(ch)`), writes an activity file, then sleeps 10 debounce periods before reading the merged report.
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/watch/watch.go
---

The test reaches into the package's buffered channel, so it is tied to the current design, and the sleep gives timing margin rather than a guarantee.
