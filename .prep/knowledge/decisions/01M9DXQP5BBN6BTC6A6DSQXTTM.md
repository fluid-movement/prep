---
type: decision
title: Tone roles and component tokens
description: '`tokens.css` gets `--tone-open/defined/ready/in-progress/done/dropped` (from `--state-*`) as tier-2 roles.'
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/static/css/**
---

Badge, glyph and table-bar use them. `--row-hover` now mixes `--surface-selected` instead of `--p-selection`. Only `tokens.css` may name `--p-*` or `--state-*`.
New tier-1 scales: `--weight-normal/semibold/bold`, `--leading-tight/body`, `--stroke`, `--stroke-thick`, `--icon-size`, `--mark-size`.
New component sizes: `--card-min`, `--row-main-basis`, `--filter-min`, `--dialog-max`, `--rail-width`, `--meter-width`, `--bar-width`, `--swatch-label`.
`--glyph-size` was renamed `--icon-size` because the checklist box shares it.
