---
type: decision
title: The contrast test reads the served stylesheet
description: The test parses the generated primitives, `--page-bg`, `--text-subtle`, the state tokens and `--tint-strength` from the stylesheet that `New` builds.
date: "2026-12-09"
issue: 01M9DSZZ5F1G6BR6H40P56AY0F
scope:
  - internal/serve/contrast_test.go
---

It checks each text token against the page, the raised surface (5% text over page), the row hover (55% selection over page) and a tint of the token itself. Mixes use sRGB rather than oklab, a small approximation. The thinnest margins are light accent, success and warning on their tints, about 0.1 to 0.2 above 4.5.
