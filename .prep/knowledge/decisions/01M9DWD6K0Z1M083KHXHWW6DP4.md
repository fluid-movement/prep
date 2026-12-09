---
type: decision
title: Card state is data-state, not :has(.alert)
description: '`data-state` is error (no data), failed (last good data plus a load error) or ok.'
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
scope:
  - internal/serve/templates/c/card.html
  - internal/serve/static/css/components/card.css
---

Only `error` sets the danger border. The old `data-failed` attribute is gone. The gallery now shows a failed card as well as an error card.
