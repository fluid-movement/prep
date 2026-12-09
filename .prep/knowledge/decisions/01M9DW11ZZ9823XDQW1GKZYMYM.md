---
type: decision
title: Installed keeps the listing for the Install that follows it
description: '`Installed` stores the plugin listing it read in a `listed` field; `Install` consumes it (`listing()`) instead of running the plugin list command again, and clears it on return, so a listing is used at most once.'
date: "2026-12-09"
issue: 01M9DF6J36R8N0CBYQXDSN8R5H
scope:
  - internal/setup/claudecode/claudecode.go
  - internal/setup/codex/codex.go
---

`Remove` clears it too. setup.install always calls Installed immediately before Install, so the listing is at most one call old. Direct callers of Install without a prior Installed still list for themselves.
