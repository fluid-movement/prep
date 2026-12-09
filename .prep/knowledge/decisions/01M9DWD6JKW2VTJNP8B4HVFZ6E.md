---
type: decision
title: The frame rule stays in base.css
description: '`.frame`, `prep-live {display:block}` and the `.prose, .section` measure rule stay in `base.css` instead of moving to `layout/frame.css`.'
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
scope:
  - internal/serve/static/css/base.css
---

The unchanged `TestOnlyTheFrameSetsThePageWidth` reads `base.css` for those rules and requires exactly one `--page-max` use there. The target's `layout/frame.css` is therefore not created. Wave 1 and wave 2 can move the rules if they update that test.
