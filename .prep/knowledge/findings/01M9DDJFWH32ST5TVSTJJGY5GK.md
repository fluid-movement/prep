---
type: finding
title: Tests need GOMODCACHE pointed at the real cache
description: Running tests with a temp HOME moves Go's default module cache, so `go test` fails with "module lookup disabled" under GOPROXY=off.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
---

Setting GOMODCACHE, GOCACHE and GOPATH to their real values while HOME and the XDG directories point at temp dirs works.
