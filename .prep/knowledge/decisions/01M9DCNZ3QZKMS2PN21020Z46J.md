---
type: decision
title: TestMain added to projects and userconfig
description: The Definition of Done requires packages that touch HOME or XDG dirs to guard them in TestMain.
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
scope:
  - internal/projects/projects_test.go
  - internal/userconfig/userconfig_test.go
---

These two packages had no guard, and the r1-D-lifecycle incident came from projects tests writing the real registry. Their existing per-test XDG overrides are kept.
