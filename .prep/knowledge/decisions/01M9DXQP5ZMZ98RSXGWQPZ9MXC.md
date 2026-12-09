---
type: decision
title: prep.js import test
description: Each `static/js/*.js` file containing `customElements.define(` must be imported by `prep.js`.
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/enforce_test.go
---

`prep-keys.js`, `prep-time.js` and `prep-live.js` are handled by the same rule; only files that define an element are required.
