---
type: decision
title: Harness.Remove reports whether it removed anything
description: setup.Harness.Remove() returns (removed bool, err error) so uninstall can tell done from skipped; Installed() only sees user scope for Claude Code.
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
scope:
  - internal/setup/**
---

Callers and test fakes updated.
