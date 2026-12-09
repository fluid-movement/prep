---
title: 'prep serve: restart on update and reload on a new build'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DBZ8GRK6V0GD01FWE735HM
  - 01M9DBZ6XE65PECA6MVP4YCCPH
tags:
  - serve
---

After prep is updated, a running web UI daemon runs the new build without the user doing anything, and open pages pick it up. prep update and just install restart the daemon only if one is running; if the restart fails, they say so and how to start it, and the update itself still succeeds. After an upgrade by other means (Homebrew, go install), open pages say that prep was updated and that prep serve should be run. Open pages reload themselves when the daemon's build changes.

## Open questions
