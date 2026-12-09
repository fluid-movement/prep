---
type: decision
title: restart checks for the lock file before taking the lock
description: 'Reason: with no lock file no daemon has ever held it, so restart returns without creating the state directory''s lock, keeping "does nothing when no daemon runs" literal.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/serve/control.go
---


