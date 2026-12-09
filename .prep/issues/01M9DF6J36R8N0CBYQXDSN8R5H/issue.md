---
title: 'just install is slow: prep setup --refresh runs silently for a long time'
kind: code
tags:
  - tooling
---

## Requirement

`just install` stalls with no output for a long time after "installed ..." while `prep setup --refresh` refreshes the Claude Code and Codex integrations; its output appears only at the end (user, 2026-12-09). Either the refresh is made fast or it shows progress as it goes, so the user can see it is not stuck.

## Open questions

- Which step of setup --refresh takes the time (plugin install commands of the harness CLIs, network)? Measure before choosing faster versus progress output.

## Context

justfile install recipe lines 23-29; internal/setup.
Related observation, same session: a running prep serve daemon was found stopped (graceful, serve.json removed, nothing in serve.log) before just install's `serve restart --if-running` step ran; neither the test suite nor the restart step reproduced it. Cause unknown.
