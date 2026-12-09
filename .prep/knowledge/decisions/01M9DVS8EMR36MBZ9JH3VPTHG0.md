---
type: decision
title: Issue paths are matched before the bundle .md rule
description: A new `links.issueRef` runs first in `resolve`.
date: "2026-12-09"
issue: 01M9DVQ6YPFDKYT1F5S849G70D
scope:
  - internal/serve/markdown.go
---

It maps `.prep/issues/<id>/...` to `/issues/<id>/...`, resolves any other path with `okf.ResolveLink` from the text's bundle path, and checks for `/issues/<seg>`. Without this, `/issues/<id>/x.md` matched the `.md` rule and went to a not-found knowledge page.
