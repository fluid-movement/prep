---
type: decision
title: Reload on a new build is the existing hello handling, unchanged
description: 'Reason: prep-live.js already reloads when the hello build differs from the page''s build attribute; the server still sends the daemon''s startup build in hello, which matches the page''s own build, so a page from the same daemon never reloads spuriously.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/serve/static/js/prep-live.js
---


