---
type: decision
title: Row depth and state color without inline styles
description: Depth is `data-depth` (rules for 0-9, deeper rows stay at 9).
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/static/css/components.css
---

State colors come from `data-tone` and the generated `--state-*`. The progress bar is a native `<progress>`.
