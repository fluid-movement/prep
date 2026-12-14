---
type: decision
title: Claude Code Remove fails and keeps the marketplace if any prep@prep install remains
description: Uninstalls prep@prep once per listed entry with --scope, in the entry's projectPath when listed.
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
scope:
  - internal/setup/claudecode/claudecode.go
---

Managed or synced scopes are reported as a failure. The marketplace is removed only when no other *@prep plugin is listed and no failure occurred.
