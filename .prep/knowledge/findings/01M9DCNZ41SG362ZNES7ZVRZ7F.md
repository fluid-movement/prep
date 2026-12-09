---
type: finding
title: Checks run, all with HOME, XDG_STATE_HOME, XDG_CONFIG_HOME and the Go paths pointed at temp or real caches
description: '- `go test -count=1 ./internal/cli` passes (full package, including the eval build test).'
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
---

- `go test -count=1 ./internal/projects ./internal/userconfig ./internal/mdstore ./internal/watch` passes.
- gofmt -l is clean on the touched packages; `go vet` passes on them.
