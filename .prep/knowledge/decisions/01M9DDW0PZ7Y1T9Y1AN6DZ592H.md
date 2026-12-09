---
type: decision
title: Stream renders by calling the normal route handler
description: '`live()` is a middleware around the mux.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
scope:
  - internal/serve/live.go
---

It handles `GET` with `Accept: text/event-stream` on `/` and `/p/...`, so the knowledge routes from the parallel agent are live without extra work. The stream renders the same route through the mux into a buffer, hashes the HTML and sends only a changed hash. It first compares a signature (the memo versions of the route's projects) and skips rendering when nothing loaded. The view event carries the whole page. The client takes `<main>`.
