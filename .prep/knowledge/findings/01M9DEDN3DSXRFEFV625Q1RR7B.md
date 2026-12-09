---
type: finding
title: Test fixtures inject ReadBuild
description: Live fixtures in live_test.go return their own build from ReadBuild; without it the default BuildID (the test binary) differs from the fixture's build and every stream would announce an update.
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
---


