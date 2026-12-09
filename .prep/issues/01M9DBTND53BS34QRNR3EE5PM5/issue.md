---
title: 'prep serve: a local live web UI for all projects'
kind: manual
tags:
  - serve
priority: high
---

The supervising human watches all of their prep projects in their normal browser on their own machine: what is actionable and in progress, the issue list with its tree and saved views, an issue's detail, and the knowledge base with working links. The page stays current on its own within about a second when agents, git or hand edits change records, without a reload and without losing its place. Copying an issue ID for an agent session is one click. It ships inside the prep binary, starts only when the user runs prep serve, runs as one detached daemon per user (prep serve, stop, status, open), is reachable only from this machine, and is read-only. Full requirements: /Users/andre/coding/tooling/prep/.prep/local/design/serve/requirements.md; final design: /Users/andre/coding/tooling/prep/.prep/local/design/serve/proposal-r3.md; rejected ideas: /Users/andre/coding/tooling/prep/.prep/local/design/serve/findings.md.

## Open questions
