---
type: decision
title: 'Tokens: `--page-max: 144rem`, `--page-gutter: space-6`, `--measure: 75ch`'
description: I kept 144rem.
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/static/css/tokens.css
---

At the 15px root this is 2160px, not the 2304px the audit says the user may expect; changing it is one token. Only the three tokens lines were added to tier 1; the rest of the file is untouched.
