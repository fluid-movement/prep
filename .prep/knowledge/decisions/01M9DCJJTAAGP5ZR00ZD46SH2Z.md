---
type: decision
title: Number requests when reload() is called, not when the load finishes
description: reload() increments `Model.loads` synchronously in Update, before returning the command, since numbering in the goroutine would order by completion, which is the bug.
date: "2026-12-09"
issue: 01M9DBZTYH22P0DDJJHHX9Y6XT
scope:
  - internal/tui/app.go
---

`Model.applied` holds the newest result applied; a result with a smaller number is dropped, including a failed one, so a stale error is not shown either.
