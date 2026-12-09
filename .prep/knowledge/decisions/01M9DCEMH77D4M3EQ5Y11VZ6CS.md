---
type: decision
title: Scan returns the registry as stored
description: Scan keeps roots that no longer exist and uses the stored identity, so a read never writes or runs git.
date: "2026-12-09"
issue: 01M9DBY1AEW50NSZEY0FGMPCES
---

It sorts newest first and derives `Collision` and `Worktree` (stat of `<root>/.git` being a regular file). Callers that need pruning use List. `readRegistry` is the raw file read; `load` (prune and save) is built on it.
