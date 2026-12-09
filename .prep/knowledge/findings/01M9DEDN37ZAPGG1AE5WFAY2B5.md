---
type: finding
title: Mutation check for the update requirement
description: Replacing the restart error handling with `return err` makes TestUpdate* fail (the update exits non-zero); the original code was restored and the tests pass again.
date: "2026-12-09"
issue: 01M9DBZAHPCSDFC700KX92PK8S
---


