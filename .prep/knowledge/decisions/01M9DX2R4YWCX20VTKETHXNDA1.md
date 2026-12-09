---
type: decision
title: Bar colours are tier-2 roles in tokens.css, not state tokens
description: --state-done goes through the text mapping (subtle becomes muted), so done and open were the same dark grey.
date: "2026-12-09"
issue: 01M9DW4RY7ENMM7PC74J4AJZBY
scope:
  - internal/serve/static/css/tokens.css
---

The bar roles (--bar-done from the decorative subtle primitive, --bar-open as a muted track) are in a marked block appended to tokens.css.
