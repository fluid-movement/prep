---
type: decision
title: restart keeps the port the daemon listens on
description: 'Reason: open pages and bookmarks use the daemon''s URL; a restart reads the port from serve.json and starts on it, so a daemon started with --port keeps that port across updates.'
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
scope:
  - internal/serve/control.go
---

Without a serve.json (daemon still starting) it fails with the reason rather than guessing.
