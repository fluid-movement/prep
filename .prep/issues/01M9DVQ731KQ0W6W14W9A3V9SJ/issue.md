---
title: Data race in TestEvalRunDoctorAndJudgeCheck
kind: code
tags:
  - tests
---

## Requirement

`go test -race ./internal/cli` fails in TestEvalRunDoctorAndJudgeCheck with a data race (cli_test.go ~50-56 and eval_test.go ~151 in the race report), on main as well. The test passes under -race, and the fix removes the race in its cause (test harness or eval code), not by disabling the test.

## Open questions
