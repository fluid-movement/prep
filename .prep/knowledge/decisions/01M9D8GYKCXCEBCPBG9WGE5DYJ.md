---
type: decision
title: A local web UI served by prep serve, a candidate to replace the TUI
description: 'User, 2026-12-09. Build a web interface served locally by prep serve, showing what the TUI shows. Reasons: richer interactivity and rendering than a terminal allows, and the option to replace the TUI later. The TUI stays for now. This relaxes ''TUI only'' (/decisions/01M529ANGQ3MCYRFEA4QXD8ZDK.md) for the web UI only; its other verdicts (screens kept, Inbox removed, two themes) still stand. Why web and not another native app: what annoyed the user about the deleted Swift app was that it was a heavy install, slow, yet another open application, and restricted in its rendering. These are the constraints the web UI must not repeat: it ships inside the prep binary with no extra install or toolchain, it is fast, it opens in a browser tab rather than its own window, and it uses full HTML and CSS rendering. The web UI is mouse-first: the TUI needed key bindings because clicking in a terminal is awkward, so few or no keyboard shortcuts are fine. Showing the page in a terminal pane with terminal-browser is nice to have, not a requirement; it would let the web UI replace the TUI''s side-by-side place entirely.'
date: "2026-12-09"
scope:
  - '**'
supersedes:
  - 01M9D8D6CXBZE5DN09WA78K331
---


