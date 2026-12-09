---
type: decision
title: Copy element
description: '`<prep-copy>` holds `<code class="id">FULL-ID</code>`, a button and a status span.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/static/js/prep-copy.js
---

It copies the text of its own `<code>` with `navigator.clipboard.writeText`. On a rejection or a missing API it selects that `<code>` and says "Press Cmd+C or Ctrl+C to copy". Without the script (`:not(:defined)`) the button is hidden. No JS runtime was available to run it, so it is covered only by a test that the served module contains the clipboard call and the message.
