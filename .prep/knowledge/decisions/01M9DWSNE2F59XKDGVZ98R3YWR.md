---
type: decision
title: Morph keeps formatted times; changed rows
description: '`beforeNodeMorphed` skips a `<time>` whose datetime is unchanged.'
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-live.js
---

Changed rows are found by comparing the server-rendered outerHTML per row id (taken from the incoming document, not the DOM) with the previous view. The first view only sets the baseline. The `data-changed` attribute lasts 2 s and drives the CSS animation. With prefers-reduced-motion it is a static tint.
