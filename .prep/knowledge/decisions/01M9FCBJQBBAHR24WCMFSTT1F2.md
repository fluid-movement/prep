---
type: decision
title: Crumbs name only containers; the nav pill carries aria-current
description: Crumbs never repeat the h1.
date: "2026-12-10"
issue: 01M9FBKQHGQS6SV4NDCMMH2MKA
scope:
  - internal/serve/page_*.go
  - internal/serve/pages.go
  - internal/serve/templates/c/crumbs.html
---

Every project page (issue list, issue, knowledge, entry, not-found in a project) shows "Projects / <project>"; the project issue list's h1 is "Issues" (root path in its title attribute; the browser tab still names the project), so the pills share one x. Overview, gallery and not-found without a project show "Projects". No crumb has aria-current; the nav pill does. The round-3 test TestEveryPageEndsItsCrumbs is replaced by TestCrumbsNeverRepeatTheTitleAndThePillMarksTheSection.
