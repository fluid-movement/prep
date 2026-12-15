---
type: decision
title: Stay on main; gate releases on green CI with local and workflow guards
description: 'Work stays on main (no PR or git flow): GitHub tag rulesets cannot require status checks, and PRs add overhead for a solo project already using orchestrate worktrees. Instead just release refuses unless the latest ci run on HEAD succeeded, just ci vets/compiles for Linux, release.yml fails early when ci on the tagged SHA is not green, and a push is followed by a gh run list check (AGENTS.md, orchestrate finish).'
date: "2026-12-15"
issue: 01M9THDY9KQY9RPVMJQ43G78YY
supersedes:
  - 01M9W9VS9MMDV80R48BWYQ324A
outcome: true
---


