---
type: decision
title: Codex Install compares versions from the kept listing
description: Codex `Install` used to call `Installed()` (a third plugin listing per pass).
date: "2026-12-09"
issue: 01M9DF6J36R8N0CBYQXDSN8R5H
scope:
  - internal/setup/codex/codex.go
---

It now takes the listing via `listing()` and compares the version with the shared helper `pluginVersion`.
