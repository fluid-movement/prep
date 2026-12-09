---
type: decision
title: Reload guard
description: A hello JSON.parse failure, a view morph failure, or a build mismatch calls one `#reload()`.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-live.js
---

It is guarded by a sessionStorage flag, cleared by the next successful morph. If storage throws, the guard counts as used, so the page cannot loop.
