---
type: decision
title: Gallery CSS is a page-only sheet
description: '`css/components/gallery.css` is excluded from `prep.css` (the `pageSheets` list).'
date: "2026-12-09"
issue: 01M9DW4RMC52DHCEYTFDVZ3H65
scope:
  - internal/serve/assets.go
  - internal/serve/pages.go
  - internal/serve/templates/layout.html
---

It is served at `/_prep/static/gallery.css` and linked through the registry's `Sheets` field. Another page-only sheet is added by appending its name to `pageSheets` and to that page's `Sheets`.
