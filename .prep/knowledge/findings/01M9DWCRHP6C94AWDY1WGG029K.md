---
type: finding
title: Two distinct races, both from one shared spec
description: 'First: two `reach` calls (build.go:568, the `crit[i]` write).'
date: "2026-12-09"
issue: 01M9DVQ731KQ0W6W14W9A3V9SJ
---

After that fix: `WorkspaceSpec.Validate` (spec.go:179 read, spec.go:182 write, reached from BuildWorkspace build.go:97). Reproduce with `go test -race -run TestEvalRunDoctorAndJudgeCheck ./internal/cli`.
