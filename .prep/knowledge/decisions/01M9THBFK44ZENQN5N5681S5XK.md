---
type: decision
title: Env isolation via a step writing to GITHUB_ENV
description: The step first exports GOMODCACHE and GOCACHE from `go env` and then sets the HOME and XDG vars, so the later steps keep the real module and build caches.
date: "2026-12-14"
issue: 01M9TH89PMZ22RXGBR9DM9H0HG
scope:
  - .github/workflows/*.yml
---

It uses `mktemp -d` (under /tmp), not RUNNER_TEMP, because the guard requires a path under the OS temp dir. In ci.yml the step comes before gofmt, so vet, test, build and `prep check` all run with it. In release.yml it comes before `go test`, which means goreleaser also runs with the temp HOME.
