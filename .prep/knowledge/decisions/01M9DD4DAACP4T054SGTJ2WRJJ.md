---
type: decision
title: Guards
description: '`Handler(port)` allows only `127.0.0.1:<port>` and `localhost:<port>` as Host, refuses `Sec-Fetch-Site: cross-site`, and sets CSP `script-src ''self''; style-src ''self''; base-uri ''none''; frame-ancestors ''none''`, plus nosniff and no-referrer.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/serve.go
---

A recoverer logs the panic with its stack and answers 500. Run listens on 127.0.0.1 only.
