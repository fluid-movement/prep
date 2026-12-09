---
type: decision
title: prep update reports a failed restart with the reason and exits 0
description: 'Reason: the restart runs the new binary''s `serve restart --if-running` after the refresh exec; its stderr (minus a leading "prep: ") is the reason, printed as "updated; daemon not restarted: <reason>; run prep serve" in text mode and as restart_error in JSON.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/cli/update.go
---

The update never fails on it.
