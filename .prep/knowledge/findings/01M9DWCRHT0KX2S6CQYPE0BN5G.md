---
type: finding
title: Cause of the sharing
description: '`evalcase.Case.Resolved()` (internal/eval/evalcase/case.go:239) returns the same `c.resolved` pointer to every caller; `run.Run` (internal/eval/run/run.go:137) passes it into `fixture.BuildWorkspace` from goroutines started by `matrix.Run` (internal/eval/matrix/matrix.go:246-254).'
date: "2026-12-09"
issue: 01M9DVQ731KQ0W6W14W9A3V9SJ
---


