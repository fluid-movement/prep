---
type: decision
title: BuildWorkspace validates a private copy of the workspace spec
description: '`WorkspaceSpec.Validate` writes `s.Name` and fills nil entries in `Projects` in place, and every parallel run of one case passes the same `*WorkspaceSpec` into `BuildWorkspace`.'
date: "2026-12-09"
issue: 01M9DVQ731KQ0W6W14W9A3V9SJ
scope:
  - internal/eval/fixture/build.go
---

`BuildWorkspace` now copies the map and shallow-copies each `Spec` before validating. Rejected: making `Validate` write only when the value differs, because the first write would still race with concurrent reads.
