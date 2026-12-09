---
title: Codex refresh in just install waits on what looks like a timeout
kind: research
tags:
  - tooling
---

## Requirement

On a new dev build, `just install` pauses for a long time inside `prep setup --refresh` for Codex (user, 2026-12-09: after "codex: refreshing..." the results and the Codex hooks warning appear only after a wait that looks like a timeout). Find which Codex CLI call waits and why, measured on the update path (marketplace remove, marketplace add from the local checkout, plugin add), and recommend a fix.

## Open questions
