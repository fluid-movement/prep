---
type: decision
title: First-change baseline is normalised
description: The baseline is taken in connectedCallback, from the live DOM.
date: "2026-12-09"
issue: 01M9DY8PJWQVQ4J64JRM93X6SY
scope:
  - internal/serve/static/js/prep-live.js
  - prep-rows.js
---

By then scripts have added aria-label and title on copy buttons, time text and title, and aria-current and data-changed. `snapshot` strips these on a clone, for both the baseline and the incoming views, so the first morph flags only real changes. Without this every row would flash on the first morph. New rows still count as changed, as before.
