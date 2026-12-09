---
type: decision
title: Crumbs data and markup
description: Page models implement `crumbs() []crumb`, and `render` reads them through the `crumbed` interface.
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
scope:
  - internal/serve/page*.go
  - internal/serve/templates/c/crumbs.html
  - internal/serve/templates/layout.html
---

The `render(w, status, name, title, body)` signature is unchanged, so the benchmark still compiles. The layout keeps `<nav class="crumbs" data-frame="crumbs" aria-label="Breadcrumb">`, so the frame test passes unchanged, and `c-crumbs` renders the `<ol data-c="crumbs">` inside it. The last item gets `aria-current="page"`, with a link only if it has an Href. Separators are drawn by CSS. The crumb items are the same as before, so the project page's only crumb, "Projects", is the current item. Wave 1 should add the page's own name as the last crumb.
