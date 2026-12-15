---
type: decision
title: Manual-tag block is a repo-level hook, not prep's before-tool hook
description: The block on hand-made version tags lives in this repository's .claude/settings.json PreToolUse hook (.claude/hooks/no-manual-tag.sh). prep's own before-tool hook ships to every project and stays context-only, so a release rule specific to this repo does not belong there.
date: "2026-12-15"
issue: 01M9WAPJ792PXGXWN63348631F
scope:
  - .claude/hooks/**
---


