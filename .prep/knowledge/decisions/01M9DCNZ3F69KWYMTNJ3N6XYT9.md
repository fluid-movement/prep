---
type: decision
title: Exit-code test calls app.fail directly
description: The E_CONFLICT mapping is in `app.fail`, and the test asserts the literal 3 for both text and JSON output.
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/cli/cli.go
---

Reaching a real E_CONFLICT through a command was not practical: the only sources are write-path checks (issue directory already exists, knowledge record already exists) that no CLI flag exposes cheaply.
