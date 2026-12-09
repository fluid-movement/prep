---
type: finding
title: Existing race in TestRunListensOnLoopbackOnly
description: '`go test -race` on internal/serve reports a data race in that earlier test: it reads a bytes.Buffer while Run writes to it.'
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
---

It is not from this change, so I did not touch it. All new tests pass under -race.
