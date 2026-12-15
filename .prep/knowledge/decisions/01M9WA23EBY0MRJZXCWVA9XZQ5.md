---
type: decision
title: Gate checks ancestry of origin/main, not branch containment
description: '`git fetch origin` then `git merge-base --is-ancestor HEAD origin/main`; simpler and exact for "origin has it".'
date: "2026-12-15"
issue: 01M9W9W5QWGG6BAS2PBG8ND5C2
scope:
  - justfile
---

The gh result is read with jq as `status conclusion`; only `completed success` passes, and empty (no run), in-progress and failed runs each refuse with their own message. No override.
