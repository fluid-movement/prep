---
type: decision
title: Layers are file plus directory, concatenated in sorted order
description: Each layer is `css/<layer>.css` if present, then `css/<layer>/*.css` sorted.
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
scope:
  - internal/serve/assets.go
  - internal/serve/static/css/**
---

The layer order is now reset, tokens, base, layout, components, utilities. I updated the one existing assertion on the layer-order string in `TestStylesheetLayersAndTiers`, because the new layout layer changes that string.
