---
type: finding
title: Mutations that the new checks catch (each applied, test run, reverted)
description: '- a: a CSS class `.row-deadmark` named only in a JS comment: TestEveryCSSClassAndDataCHasMarkup fails ("class .row-deadmark has no template emitting it").'
date: "2026-12-09"
issue: 01M9DY8PW7Z6PQRHZM0PGKHWN6
---

The old regex accepted it.
- b: removing the crumbs cell from the gallery (the site header still shows crumbs): TestGalleryHasACellForEveryVariant fails for both themes. Variants are now read from parsed cells (x/net/html), including the table-bar rect tones and the folded/open group.
- c: `[data-state="ghost"]` in row.css: TestCSSAttributeSelectorsNameEmittedValues fails. Values are checked against template literals, script literals and Go value lists (stateNames, groupOrder, priorities).
- d: `padding-block: 0.5rem` in row.css: TestComponentsUseRoleAndComponentTokensOnly fails. `var( --p-` with whitespace is matched too.
- e: dropping the id from c-row: "4 rows or entries have no id"; giving every entry the id "same": "id used twice". TestDOMIDsAreUniqueAndStable covers overview, project, tree, knowledge, issue, entry and gallery pages, plus equal ids across two renders. It found the g-open collision above.
- f: `--dead-a: 1px; --dead-b: var(--dead-a)` with nothing using --dead-b: TestNoTokenIsUnused fails for both (transitive use). `--space-1x` is no longer satisfied by a script naming `--space-10`-style prefixes (boundary match; unit-tested).
