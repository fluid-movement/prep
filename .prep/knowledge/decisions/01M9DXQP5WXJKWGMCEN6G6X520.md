---
type: decision
title: Structure test
description: 'Routes rendered: overview, project list (and `?tree=1`), two issues, the knowledge list, two entries, the gallery, an unknown path and an unknown project.'
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/enforce_test.go
---

It uses `golang.org/x/net/html`, now a direct dependency (the `// indirect` marker was removed in `go.mod`; `go mod tidy` is clean).
Checks: one h1, first in the document, no level skipped, no h1 in `.prose`, exactly one `main`, every `nav` labelled, and no repeated nav labels (the gallery is exempt).
