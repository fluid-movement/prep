---
title: 'CI and release workflows fail on Linux: test guard needs temp HOME/XDG, Getsid is darwin-only'
kind: code
tags:
  - release
  - ci
priority: high
---

The v0.5.0 push failed ci and release (no release archives were published; the release job runs go test first). Causes, from the logs of run 49316076331 and the ci run:
1. internal/projects and internal/userconfig test binaries refuse to run: the test guard requires HOME, XDG_STATE_HOME and XDG_CONFIG_HOME to point into temp dirs, and the workflows (.github/workflows/ci.yml, release.yml) run go test ./... with the runner's real HOME.
2. internal/serve/lifecycle_test.go:50 and :336 use syscall.Getsid, which does not exist on Linux, so go vet and go test fail to build there (it works on darwin only).
The main CI has been red since at least 19d26c9; v0.4.0 and earlier were green.

## Open questions
