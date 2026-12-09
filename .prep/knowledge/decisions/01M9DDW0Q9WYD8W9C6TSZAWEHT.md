---
type: decision
title: Client
description: '`<prep-live build="...">` wraps the layout.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
scope:
  - internal/serve/static/js
  - templates/layout.html
---

It uses `EventSource` on its own URL while `document.visibilityState` is visible and closes it when hidden. A `hello` with another build reloads the page. A `view` morphs `<main>` with idiomorph (`innerHTML`, `ignoreActiveValue`; the `open` attribute of `<details>` is never overwritten, so reader state survives). Rows already have `id` equal to the issue ID. On a connection error it shows the "disconnected" bar. The browser retries by itself; when the stream is refused and closed, it retries with backoff of 1 s doubling to 15 s.
