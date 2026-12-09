---
type: decision
title: Live dot
description: '`prep-live` finds `[data-live-dot]` anywhere in the document, because the header sits outside `<prep-live>`.'
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
scope:
  - internal/serve/static/js/prep-live.js
  - css/components/live.css
---

It sets `data-state` to live or reconnecting and the title. It does nothing if the dot is absent. The dot is grey without JS or a state.
