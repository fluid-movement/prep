---
type: decision
title: Card component removed, not just its gallery cell
description: c-card, card.css, the `card` type, its DomID and the `--card-*` tokens had no production user since the overview became a table, so they were deleted along with their test.
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/**
---

`projectRow.DomID` is the only p-<key> id left.
