---
title: 'prep serve run: foreground web server with overview, issue list and detail'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DBY1AEW50NSZEY0FGMPCES
tags:
  - serve
---

A hidden command, prep serve run [--port N], serves the web UI in the foreground on 127.0.0.1 (default port 9239). It shows an overview of all registered projects, each project's issue list (tree by default, saved views and filters with exactly the TUI's results and order) and an issue's detail, with a one-click copy of every issue ID. The user reloads by hand in this slice; live updates and the detached daemon come in later issues. It is read-only: it never writes in a project or in the registry. It is reachable only from this machine and refuses requests from other web sites. The frontend has no framework and no build step and is a CSS design system, so the look changes through tokens, not templates; a gallery page shows every component variant in both themes.

## Open questions
