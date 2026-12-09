---
type: decision
title: Tests run daemons as re-executions of the test binary
description: TestMain dispatches `helper-daemon` (the real RunDaemon) and `helper-fake` (a fake daemon in ok, hung or stubborn mode, the last two ignoring SIGTERM).
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
scope:
  - internal/serve/lifecycle_test.go
---

Everything uses an injected state dir, 127.0.0.1 ports, and kills what it starts. Test environment variables avoid the PREP_ prefix because the daemon strips it.
