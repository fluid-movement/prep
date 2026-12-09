---
type: finding
title: The server sends a view event immediately on connect
description: live.go sends "view" as soon as a stream opens, so the first view only sets the baseline for change highlighting.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
---

A change between page load and stream open is not highlighted.
