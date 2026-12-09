---
type: decision
title: Section bodies and gallery
description: '`c-section` now prints rendered HTML in a `div.prose` instead of a `<pre>`.'
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/serve/templates/components.html
  - internal/serve/templates/gallery.html
  - internal/serve/pages.go
  - internal/serve/static/css/components.css
---

A new `c-entry` component is shown in the gallery in both themes. The gallery's sample text uses an issue-ID link rather than an https link, because TestPagesHaveNoInlineStylesOrScriptAndSendCSP rejects `https://` anywhere in a page.
