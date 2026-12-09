---
type: decision
title: Keys
description: The module ignores keys with ctrl/meta/alt, while typing (input, textarea, select, contenteditable), and while the help dialog is open.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-keys.js
---

Enter opens the selected row only when focus is not on a link, button or summary. `c` with no selection copies the page's own copy element (issue and entry pages). Any element with `data-keys-help` opens the help, for the header agent's `?` hint. g-chords are `/`, `/p/<id>/` and `/p/<id>/k/`, taken from location.
