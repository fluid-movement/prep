---
type: decision
title: Selection survives morphs by row id
description: The selected id is kept in a variable.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-keys.js
---

prep-live dispatches `prep:morphed` on document after each morph and the keys module re-applies aria-current, because the server does not render it. Rows need an id, so the fixed knowledge and card ids also serve this.
