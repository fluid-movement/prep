---
type: finding
title: Restart tests use the fake daemon and the test binary as daemon
description: TestRestartDoesNothingWithNoDaemon and TestRestartReplacesADaemonOfAnotherBuild (internal/serve/lifecycle_test.go) follow the existing startFake/controller pattern.
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
---

TestStreamSaysWhenTheExecutableHasAnotherBuild (internal/serve/live_test.go) uses newLiveWith and a fake clock; it checks the announcement after the 5 s check, once per stream, and that the executable is read twice in 6.5 s with two streams.
