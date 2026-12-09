---
type: decision
title: The update notice is an SSE "updated" event carrying the message
description: 'Reason: each stream sends "updated" once, before its next view, and a new stream sends it on connect while the build differs; prep-live.js fills a `.live-notice` element outside `<main>` so morphs do not remove it.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/serve/live.go
  - internal/serve/templates/layout.html
  - internal/serve/static/js/prep-live.js
  - internal/serve/static/css/components.css
  - internal/serve/templates/gallery.html
---

The text lives in the event data and in the layout's element, and the component is in the gallery per the design rule.
