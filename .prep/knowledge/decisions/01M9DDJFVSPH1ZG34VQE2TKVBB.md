---
type: decision
title: Issue text resolves relative links from the bundle root
description: Relative `.md` links in issue text (requirement, context, history and so on) resolve from "/", the bundle root.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/markdown.go
  - internal/view/detail.go
---

Links in a record's body resolve from that record's own path. The reason is that issue text has no bundle directory. This is an assumption to confirm.
