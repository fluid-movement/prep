---
type: decision
title: Change detection is a generation counter per project
description: '`tracker` keeps a cached map of directory mtimes under `.prep/` (minus `local/`) and a cached file list with (mtime, size).'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
scope:
  - internal/serve/live.go
---

A tick stats the directories and re-lists only a changed one. The file list is stat'ed when 5 s have passed on the injected clock, or on a forced poll (page requests). A vanished directory causes a full re-walk. Every observed change increments `gen`, and the memo compares generations. This avoids hashing thousands of entries per tick.
