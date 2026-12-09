---
type: decision
title: Copy takes a copyID
description: '`c-copy` input is `copyID{ID,Head,Tail}`; `copyid` template func for plain IDs.'
date: "2026-12-09"
issue: 01M9DY8PQD38MRHKEGC5HWNHS6
scope:
  - internal/serve/templates/c/copy.html
  - components.go
---

The row-id template and per-row role=status span are gone. Full form keeps `<code class="id">ID</code>`.
