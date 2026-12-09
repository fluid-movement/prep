---
type: finding
title: Leftovers removed
description: '- `.nowrap` in `utilities.css` was unused.'
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
---

- `.page-facts` in `layout/page-head.css` was unused.
- `--radius-round` was unused.
- `tokens.css` had an unclosed `:root {` block from the wave 1 merge. The List block was missing its `}` and the Overview block was nested inside it. It is now three separate blocks, so the rest of the file no longer depends on auto-closing.
- `.live-dot` in `layout/header.css` duplicated `[data-live-dot]` in `live.css`. It now only sets `margin-inline-start: auto`.
- A fallback `var(--text-lg, 1.125rem)` in `keyboard.css` was dropped.
- No gallery cell for an old variant was found, so the gallery lost nothing.
