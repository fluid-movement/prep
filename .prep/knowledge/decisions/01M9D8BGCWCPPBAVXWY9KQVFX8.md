---
type: decision
title: A local web UI served by prep serve, a candidate to replace the TUI
description: 'User, 2026-12-09. Build a web interface served locally by prep serve, showing what the TUI shows. Reasons: richer interactivity and rendering than a terminal allows, and the option to replace the TUI later. The TUI''s one advantage, sitting side by side with the harness, is kept by rendering the page in the terminal with terminal-browser. The TUI stays for now. This relaxes ''TUI only'' (/decisions/01M529ANGQ3MCYRFEA4QXD8ZDK.md) for the web UI only; its other verdicts (screens kept, Inbox removed, two themes) still stand. Unlike the deleted Swift app, the web UI is in Go, in-process with the domain, and agents can verify it in a browser.'
date: "2026-12-09"
scope:
  - '**'
---


