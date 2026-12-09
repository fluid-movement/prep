---
type: decision
title: TestMain in cli keeps the Go paths
description: TestMain now redirects HOME, XDG_STATE_HOME and XDG_CONFIG_HOME.
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/cli/projects_test.go
---

Before doing so it copies the real GOPATH, GOMODCACHE and GOCACHE (from `go env`) into the environment, because the eval test runs `go build` and would otherwise look for modules and build cache under the temp HOME.
