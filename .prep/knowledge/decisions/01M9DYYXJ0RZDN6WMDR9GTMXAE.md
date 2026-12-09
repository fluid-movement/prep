---
type: decision
title: Header height is a token, gutter is the single .frame rule
description: '`--header-height` fixes the bar (nowrap; the last crumb ellipsises at `--crumb-max`).'
date: "2026-12-09"
issue: 01M9DY8PQD38MRHKEGC5HWNHS6
scope:
  - internal/serve/static/css/layout/header.css
  - tokens.css
---

I could not reproduce the 45px overview gutter from the audit on fresh loads; every page measured 23px at 800.
