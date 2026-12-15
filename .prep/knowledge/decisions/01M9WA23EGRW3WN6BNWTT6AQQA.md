---
type: decision
title: Linux test compile loops over `go list ./...`
description: '`GOOS=linux go test -c -o /dev/null "$p"` per package; packages without tests exit 0 silently, so no grep filtering was needed.'
date: "2026-12-15"
issue: 01M9W9W5QWGG6BAS2PBG8ND5C2
scope:
  - justfile
---


