---
type: decision
title: One shared selector module, prep-rows.js
description: prep-rows.js exports `rowSelector` (`[data-c="row"][id], [data-c="entry"][id]`) and `titleSelector`.
date: "2026-12-09"
issue: 01M9DY8PJWQVQ4J64JRM93X6SY
scope:
  - internal/serve/static/js/*
---

It also holds pageRows, the list save and load for `[`/`]`, `snapshot` and `RowChanges`. prep-keys.js and prep-live.js import from it and carry no selector of their own. The test checks this. prep.js does not import it, because it defines no custom element.
