---
type: decision
title: '`[`/`]` use a list saved in sessionStorage on opening a row'
description: Clicking a row or entry title on a page with rows saves the visible rows' paths under `prep-list`.
date: "2026-12-09"
issue: 01M9DY8PJWQVQ4J64JRM93X6SY
scope:
  - internal/serve/static/js/prep-keys.js
  - prep-rows.js
---

`[` and `]` find the page's pathname in that list. Without a list, or when the page is not in it, they do nothing. Enter goes through `.click()`, so it saves too. Reaching a detail page by other means (typed URL, rail link) keeps the old list, and `[`/`]` then work only if that page is in it.
