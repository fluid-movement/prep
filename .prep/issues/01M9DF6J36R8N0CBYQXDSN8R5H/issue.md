---
title: 'just install is slow: prep setup --refresh runs silently for a long time'
kind: code
tags:
  - tooling
---

## Requirement

`just install` runs silently for a long time after "installed ..." while `prep setup --refresh` refreshes the Claude Code and Codex integrations; its output appears only at the end (user, 2026-12-09). Measured: about 5 s in the dev path, no network, about seven serial harness CLI calls of about 0.5 s each, with Install repeating the plugin list calls Installed already made. setup --refresh shows progress as it goes, so the user can see it is working, and drops the duplicate list calls.

## Open questions
