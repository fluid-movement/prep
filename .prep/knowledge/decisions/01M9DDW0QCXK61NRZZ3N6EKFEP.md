---
type: decision
title: Pages and time
description: 'Failed-load note: `c-failed` component, "last update failed: <error>", shown on project, issue and overview cards while the last good data is shown; a project never loaded still shows the old error alert.'
date: "2026-12-09"
issue: 01M9DBZ6XE65PECA6MVP4YCCPH
---

The issue page shows Claimed and Resolved as `<time datetime>` (component `c-time`, absolute UTC text). The browser rewrites them as relative times (`prep-time.js`, also after each morph). Pages never read the server clock (tested with two clocks). The gallery shows `c-failed`, `c-time` and the status bar.
