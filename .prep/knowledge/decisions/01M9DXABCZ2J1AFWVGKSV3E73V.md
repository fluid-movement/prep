---
type: decision
title: Knowledge lists use the one-line c-entry, not the issue row
description: Knowledge entries render as one line (kind glyph, title, tags, age, muted description); issue rows keep c-row
date: "2026-12-09"
issue: 01M9DW4S3NHKZQF4S9YGAJX4ZX
---

Orchestrator, 2026-12-09, UX round 2. The earlier rows issue required knowledge entries to share c-row; round 2's target asks for one line per entry with a kind glyph, an age and a muted one-line description, which c-row cannot show without branching on kind. Knowledge lists therefore use c-entry, and the rows test now pins issues to c-row and knowledge to c-entry. Supersedes the "same row component" criterion of the rows issue.
