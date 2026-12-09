---
type: decision
title: One live region created by JS
description: I removed the per-copy `.copy-status` span from c/copy.html.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-copy.js
  - internal/serve/templates/c/copy.html
---

The `.copy-live` div (role=status, aria-live=polite) is appended to body, outside `<main>`, so morphs leave it alone. live.css styles it as a toast. `.copy-status` is still in copy.css, which I do not own and is now dead.
