---
type: decision
title: What screens show is computed once in internal/view, with TUI semantics
description: 'User decision 2026-12-09 after design review: the TUI''s semantics are canonical for the web UI. The CLI and TUI disagree today (view plus filter is a union in the CLI and an intersection in the TUI; default view; context rows; three knowledge orderings). A pure internal/view package over the loaded domain tree and knowledge bundle computes rows, views intersected with filters, the default view, knowledge order, entry-issue links and issue detail; the TUI''s pure layout code moves into it, behaviour unchanged, and both the TUI and prep serve call it. internal/serve never imports internal/cli or internal/tui. The CLI''s differing semantics are a separate issue.'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/view/**
---


