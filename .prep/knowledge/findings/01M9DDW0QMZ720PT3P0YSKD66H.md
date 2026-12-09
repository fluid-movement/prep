---
type: finding
title: Race in an existing test
description: '`go test -race` reports a data race in `TestRunListensOnLoopbackOnly` (serve_test.go): `Run` writes its output to a `bytes.Buffer` that the test reads.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
---

It predates this change and I left it. My tests pass with `-race -count=3`.
