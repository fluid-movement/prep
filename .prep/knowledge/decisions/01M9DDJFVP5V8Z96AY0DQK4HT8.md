---
type: decision
title: Link resolution rules
description: http and https links stay external with `target="_blank" rel="noopener"`.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/markdown.go
---

A bare ULID destination goes to `/p/<key>/i/<id>`. A destination ending in `.md` is resolved with okf's rule (`okf.ResolveLink`) and goes to `/p/<key>/k/<bundle path>`. Everything else, including javascript:, mailto:, other relative files, fragments and scheme-relative URLs, renders as plain text.
