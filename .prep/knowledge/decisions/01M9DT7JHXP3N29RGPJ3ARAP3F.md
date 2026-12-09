---
type: decision
title: Status tints are 6%, from one token
description: '`--tint-strength: 6%` replaces the 16% badge tint and the 12% alert, notice and status tints.'
date: "2026-12-09"
issue: 01M9DSZZ5F1G6BR6H40P56AY0F
scope:
  - internal/serve/static/css/tokens.css
  - internal/serve/static/css/components.css
---

At 12% and 16%, light accent, success and warning text fell to 3.97 to 4.46:1 on their tint. 6% is the value at which every text token passes on its own tint in both themes; accent is the limit at 4.60:1. Badge and alert backgrounds are much paler. The alternative, darkening light accent, success and warning in internal/palette, would also change the TUI's light theme.
