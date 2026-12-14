---
type: decision
title: Purge never follows symlinks
description: Lstat first; symlinks and non-directories are removed with os.Remove, only real directories get RemoveAll.
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
scope:
  - internal/cli/uninstall.go
---

Tests cover symlinked config.yaml, subdirectory and config directory.
