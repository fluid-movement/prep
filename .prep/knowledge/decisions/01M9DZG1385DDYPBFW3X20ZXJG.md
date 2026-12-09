---
type: decision
title: Viewport units are not design literals
description: The literal-length check flags px, rem, em and ch in any property, except 0, 1px hairlines and var() fallbacks.
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
scope:
  - internal/serve/enforce_test.go
---

100vw/100dvh are allowed. Three real literals were tokenised (`--underline-offset`, `--mark-size / 2`, and `1lh` centring the timeline dot).
