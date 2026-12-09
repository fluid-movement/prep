---
type: decision
title: Quiet text is drawn from muted, not from the palette's subtle tone
description: The palette's subtle token is a decoration tone (2.38:1 light, 2.90:1 dark against the page).
date: "2026-12-09"
issue: 01M9DSZZ5F1G6BR6H40P56AY0F
scope:
  - internal/serve/assets.go
  - internal/serve/static/css/tokens.css
---

The TUI uses it for borders, so changing it in internal/palette would change the TUI look. `textToken` in assets.go maps subtle to muted for every state colour in the primitives, and tokens.css sets `--text-subtle: var(--p-muted)`. Muted meets 4.5:1 on all backgrounds and is still quieter than primary text in both themes.
