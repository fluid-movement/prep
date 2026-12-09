---
type: decision
title: Post-install test runs a fake release through httptest
description: '`newUpdater` is swapped for an `update.Updater` pointed at an httptest server that serves a checksummed tar.gz whose "prep" entry is a shell script.'
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/cli/update.go
  - internal/cli/cli_test.go
---

The script appends its arguments to a file in a temp dir. The test asserts the file contains `setup --refresh`. The test is skipped on Windows because the fake binary is a shell script.
