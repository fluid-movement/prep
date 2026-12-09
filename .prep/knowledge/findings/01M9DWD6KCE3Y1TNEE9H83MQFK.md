---
type: finding
title: Knowledge list and entry pages no longer show "unavailable" when last good data exists
description: Before, those two handlers rendered the unavailable page whenever the load error was non-nil, even with a last good tree.
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
---

Folding "unavailable" into `lookup` (tree is nil) means they now show the last good data, as the issue page already did. They show no "last update failed" note. This is the one visible difference from before and is not covered by a test. If it must stay as it was, `lookup` needs a flag.
