---
type: decision
title: Marketplace listing is read once, in Install, not by Installed
description: '`Installed` only reads the plugin listing; the marketplace listing is read only in `Install` and `Remove`, never twice per pass.'
date: "2026-12-09"
issue: 01M9DF6J36R8N0CBYQXDSN8R5H
scope:
  - internal/setup/claudecode/claudecode.go
  - internal/setup/codex/codex.go
---

Making Installed read it would add a harness call to every status survey, including the interactive chooser.
