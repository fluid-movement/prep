---
type: decision
title: New internal/testguard for the TestMain guard
description: '`testguard.Main()` exits 2 unless HOME, XDG_STATE_HOME and XDG_CONFIG_HOME resolve (symlinks, nonexistent tails) under the temp dir or /tmp.'
date: "2026-12-09"
issue: 01M9DBY1AEW50NSZEY0FGMPCES
scope:
  - internal/projects
  - internal/userconfig
---

Both packages call it from `main_test.go`. These two packages' tests now fail unless the three variables are set to temp dirs, so a plain `go test ./...` fails there by design. I ran with `HOME=$D XDG_STATE_HOME=$D/s XDG_CONFIG_HOME=$D/c`.
