---
type: decision
title: prep serve daemon identity is a lifetime lock, stopped by signal
description: 'Design review 2026-12-09 (proposal-r3). The daemon is alive exactly while it holds an exclusive flock on $XDG_STATE_HOME/prep/serve.lock; serve.json (0600: pid, port, version, build ID, start time) is written by the lock holder after binding and is valid only while the lock is held. Reasons: identifying the daemon by its port let a port change or a hung daemon produce two daemons or an unstoppable one; a kernel-released lock needs no stale-file or pid-reuse handling. prep serve stop sends SIGTERM then SIGKILL to the pid in serve.json; OS signal permissions keep other users out, so there is no token and no stop endpoint. Build identity is a hash of the executable (development builds share version strings); another build or a hung daemon is replaced. macOS and Linux only; Windows is not supported (user). Default port 9239, changed per start with --port, no config key (older binaries reject unknown config keys).'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/serve/**
---


