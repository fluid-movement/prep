---
type: decision
title: Unknown but well-formed issue IDs still link to the issue route
description: The markdown layer has no knowledge of which issues exist, so an unknown valid ID links to `/p/<key>/i/<id>`, which shows not-found.
date: "2026-12-09"
issue: 01M9DVQ6YPFDKYT1F5S849G70D
scope:
  - internal/serve/markdown.go
---

This is the behaviour criterion 2 asks for.
