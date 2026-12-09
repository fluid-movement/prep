---
type: decision
title: Shared goldmark instance
description: '`mdEngine` is built once.'
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/markdown.go
---

The links travel in the parse context; an AST transformer (`resolveLinks`) resolves every link and autolink and leaves href/ext as node attributes, which the stateless renderer reads.
