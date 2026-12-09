---
type: decision
title: A running prep serve daemon is restarted by the new binary after an update
description: 'Design review 2026-12-09. prep update (next to its existing setup --refresh exec of the new binary) and just install run the new binary''s prep serve restart --if-running, which does nothing when no daemon runs. A failed restart prints the reason and does not fail the update. After upgrades by other means, the daemon notices its executable''s build ID changed and pages say prep was updated. Nothing ever starts a daemon that is not running (user: not everyone needs it; automatic starts could cause problems in cloud environments).'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/cli/update*
---


