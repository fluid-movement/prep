---
title: 'prep serve: live updates without reload'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DBY2STF90RCGH6CPS5D758
tags:
  - serve
---

Open pages of the web UI stay current on their own. A change to a shown project's records appears within about a second for prep writes and git operations, and within about 5 seconds for in-place edits by an editor; the overview is current within about 2 to 3 seconds. Pages update without a reload and keep their scroll position and open sections (folds are native details elements). Continuous writes by an agent never freeze the page, and agents' prep writes are delayed by at most one load. Only tabs that are visible cost anything: with no visible tab the server does no periodic work. If a project fails to load, the page keeps its last good content and says the last update failed. A lost connection shows as disconnected and recovers by itself.

## Open questions
