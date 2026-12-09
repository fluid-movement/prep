---
type: decision
title: just install runs the restart after the refresh step and never fails the recipe
description: 'Reason: the restart''s own output names the problem; on failure the recipe echoes "note: the running prep serve was not restarted; run prep serve" and continues.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - justfile
---


