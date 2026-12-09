---
type: decision
title: Wrap the load result instead of adding a field to loadedMsg
description: The existing tests build `loadedMsg{tr, err}` positionally, so adding a field would force edits to those tests.
date: "2026-12-09"
issue: 01M9DBZTYH22P0DDJJHHX9Y6XT
scope:
  - internal/tui/app.go
  - internal/tui/app_test.go
---

reload() now returns `loadMsg{seq, loadedMsg}`. The `loadedMsg` case still applies results unconditionally (tests use it directly). The new `loadMsg` case does the ordering check. Both cases call a new `loaded` method.
