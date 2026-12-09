---
type: finding
title: 'Measured: agent write wait (criterion 4)'
description: '`TestProbeAgentWritesWhileStreamsTick` (skipped unless `PREP_SERVE_PROBE=1`) copies the worktree''s `.prep` (303 issues, 425 knowledge entries) to a temp dir, runs 3 real-clock streams (overview plus 2 project streams) and times `Store.Apply`.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
---

A write is made every 137 ms, 40 writes per run; two runs:
- without streams: median 8 ms, max 15-17 ms;
- with streams, every write causing a load: median 8 ms, p95 73 ms, max 73-74 ms (about one load).
21 loads and 48 sends for 40 writes. Under the 100 ms limit.
