---
type: decision
title: Release CI gate lives only in just release
description: The release workflow gets no CI check of its own; releases go through just release, which refuses unless CI is green on HEAD. The workflow's test step stays as is.
date: "2026-12-15"
issue: 01M9W9W5QWGG6BAS2PBG8ND5C2
scope:
  - justfile
supersedes:
  - 01M9W9W26ERFYF06AT9J55Y9DF
---


