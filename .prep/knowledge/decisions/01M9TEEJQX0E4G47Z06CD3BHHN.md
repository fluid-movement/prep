---
type: decision
title: uninstall is dispatched before project resolution, like serve
description: Normal dispatch records activity, failures and registry use, which would read or write a project's .prep or the state being purged.
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
scope:
  - internal/cli/cli.go
  - internal/cli/uninstall.go
---

uninstall works in any directory.
