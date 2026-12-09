---
title: 'prep serve: detached daemon with stop, status and open'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DBY2STF90RCGH6CPS5D758
tags:
  - serve
---

prep serve starts the web UI as one detached daemon per user and returns the terminal at once, printing http://127.0.0.1:<port>/. Running it again when the same build is running says so; a daemon of another build, on another port or hung is replaced. Two concurrent starts never leave two daemons, and changing the port never does either. prep serve --port N changes the port for that start; a port taken by another program fails with a clear message. prep serve stop stops it (also a hung one), prep serve status reports whether it runs, its URL, pid, version and whether its build matches, and prep serve open opens the overview in the default browser, or says how to start the daemon when none runs. Nothing starts a daemon except prep serve. The commands work outside any prep project. Windows is not supported: prep serve says so there.

## Open questions
