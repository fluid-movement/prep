---
type: decision
title: restart --if-running requires the flag
description: 'Reason: the brief says nothing but prep serve starts a daemon; a bare `serve restart` would start one when none runs, so it is a usage error without `--if-running`.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/cli/serve.go
---


