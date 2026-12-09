---
type: decision
title: prep serve detects changes by polling what visible tabs show
description: 'Design review 2026-12-09. No fsnotify in prep serve: on macOS kqueue holds a descriptor per file, thousands per project. Each visible tab''s stream ticks (500 ms for a project route, 2 s for the overview) and stats a cached list of the directories under .prep/ except local/ (prep writes via temp file and rename, and git recreates files, so directory mtimes change); every 5 s it stats the cached file list for in-place edits. A per-project memo stores the fingerprint taken before the last load, so writes during a load trigger the next load; loads are at least one tick apart because back-to-back loads starved agents'' writes in a probe. No settle wait and no discard rule (sustained agent writes would freeze the page). No visible tab means no work. Pages show stored evidence only and absolute times formatted in the browser, so neither git nor the clock is an input. Mtime-restoring edits and same-second edits on 1 s-resolution filesystems may go unseen (accepted).'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/serve/**
---


