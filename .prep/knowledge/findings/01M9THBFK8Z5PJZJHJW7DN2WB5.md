---
type: finding
title: No other Linux build breaks
description: '`GOOS=linux go vet ./...` is clean, and `GOOS=linux go test -c` compiles for every package.'
date: "2026-12-14"
issue: 01M9TH89PMZ22RXGBR9DM9H0HG
---

go.mod already listed x/sys as a direct requirement, and `go mod tidy` changed nothing. `go test ./internal/serve` passes locally with temp HOME and XDG dirs. I did not run the full suite.
