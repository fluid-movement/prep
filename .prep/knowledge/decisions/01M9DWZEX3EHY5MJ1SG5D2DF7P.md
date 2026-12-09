---
type: decision
title: Short ID copies the full ID without JS changes
description: '`<code class="id" title="FULL"><span class="id-head">first 20</span>last 6</code>`; the head is `display:none` but is still text, so prep-copy''s `code.textContent` (and any selection) is the full ID.'
date: "2026-12-09"
issue: 01M9DW4RS7N9KP6KGNJAG1KZB3
scope:
  - internal/serve/templates/c/row.html
  - static/css/components/row.css
---

Template `row-id` (no c- prefix, so no gallery data-c requirement).
