---
type: decision
title: prep uninstall removes prep completely except project .prep data
description: A new prep uninstall command stops the prep serve daemon, removes the Claude Code and Codex integrations (all scopes, keeping sibling plugins from the marketplace), and deletes the binary. --purge also deletes per-user state (~/.local/state/prep, ~/.config/prep). It never touches .prep directories in projects; the user removes those by hand. just uninstall calls it.
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
scope:
  - internal/cli/**
  - internal/setup/**
  - justfile
---


