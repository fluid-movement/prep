---
type: decision
title: Memo takes the fingerprint before the load, under its own mutex
description: '`ensure` polls, then compares with the stored value, then loads, and stores the pre-load value.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
scope:
  - internal/serve/live.go
---

The load is skipped when the previous load started less than `minLoadGap` (400 ms) ago. That is a little under the 500 ms tick, so timer jitter does not skip a tick; a skipped load happens on the next tick. A failed load stores the fingerprint as well, so a broken project is not reloaded every tick until it changes. It keeps the last good tree and the error.
