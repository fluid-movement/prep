---
type: finding
title: The update test's fake release is now shared
description: The update tests build their fake release in fakeRelease (internal/cli/cli_test.go).
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
---

TestUpdateRunsTheNewBinaryToRefresh now expects two invocations of the new binary (setup --refresh, then serve restart --if-running). TestUpdateSaysWhenTheDaemonIsNotRestarted uses a script that fails for `serve` and checks the update still succeeds with the message.
