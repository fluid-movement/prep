---
type: decision
title: The layout owns header, breadcrumb and title block
description: '`layout.html` emits `<nav class="crumbs" data-frame="crumbs">` and `<header class="page-head" data-frame="head">` and calls three templates each page must define: `crumbs`, `head` (the h1 and facts) and `content`.'
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/templates/*.html
---

A page that omits one fails to render (500), so a page cannot opt out of the frame. This is what the mutation "rename knowledge's head" hits: I ran it and TestEveryPageUsesTheSharedFrame fails with status 500. The overview defines an empty `crumbs`, which `.crumbs:empty` hides. `issue-head`/`issue-facts` became `page-head`/`page-facts`.
