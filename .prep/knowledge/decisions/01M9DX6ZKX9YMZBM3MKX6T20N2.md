---
type: decision
title: History is parsed as dated lines; undated text stays a section
description: 'Lines of the form "- <RFC3339> actor: text" become events, newest first, continuation lines joined.'
date: "2026-12-09"
issue: 01M9DW4S3NHKZQF4S9YGAJX4ZX
scope:
  - internal/serve/page_issue.go (historyTimeline)
---

A history with no dated line keeps the old markdown section.
