---
type: decision
title: Done and dropped badges now draw in muted, the same tone as open
description: Done and dropped used the subtle state token, which is now text-safe only as muted.
date: "2026-12-09"
issue: 01M9DSZZ5F1G6BR6H40P56AY0F
scope:
  - internal/serve/assets.go
---

Open is also muted, so in the web UI done, dropped and open share a colour and are told apart by their label. The TUI keeps its own state colours because it reads palette.StateToken directly.
