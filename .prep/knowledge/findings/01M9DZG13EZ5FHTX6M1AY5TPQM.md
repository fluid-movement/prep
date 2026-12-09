---
type: finding
title: Code review findings already fixed by wave A
description: 'Seen already fixed in the current code: CR 1 (shared rowSelector in prep-rows.js), CR 3 (no per-row status span), CR 5 (crumbs end in the page''s own unlinked step) and CR 8 (the ?'
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
---

hint is in the site header). CR 2, 4, 9 and 10 were not in this brief's scope and were not re-checked. Still open and fixed here: 6, 7, 11, 12, 13 and holes a-f. The stale `TestStableIDs` assertion (knowledge rows `id="k-..."` on `li.row`) had survived wave A and was only passing through the gallery; it now checks the knowledge page's `li.entry` ids.
