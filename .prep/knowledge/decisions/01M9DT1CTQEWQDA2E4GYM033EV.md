---
type: decision
title: 'Web UI design direction: a dense, calm developer tool'
description: 'prep serve''s look follows Linear and the GitHub issue list: tight rows, strong type hierarchy, little chrome, good use of wide screens'
date: "2026-12-09"
scope:
  - internal/serve/**
---

User, 2026-12-09, design review of prep serve. The web UI aims for a dense, calm developer-tool look like Linear or the GitHub issue list: tight rows, a strong typographic hierarchy, little chrome, and full use of wide screens up to one page-width token. Rejected: mirroring the TUI screen for screen in the browser. Layout and width are owned by one page frame and tokens, so a visual fix happens in one place.
