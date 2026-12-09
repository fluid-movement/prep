---
type: decision
title: Issue paths without a valid ID are plain text
description: A path under `issues/` whose segment is not a valid ULID renders as plain text, like other unresolvable links.
date: "2026-12-09"
issue: 01M9DVQ6YPFDKYT1F5S849G70D
scope:
  - internal/serve/markdown.go
---

It does not fall through to the `.md` or bare-ID rules. Reason: the issue route would show not-found for it, and the brief's criteria only cover valid IDs that are unknown.
