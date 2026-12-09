---
type: decision
title: Copy action
description: 'The button is an inline-SVG icon (aria-label "Copy ID"), hidden by opacity (not display) so it stays focusable and appears on `:hover` and `:focus-within`; `@media (hover: none)` shows it always.'
date: "2026-12-09"
issue: 01M9DSZZA2TEF56RY4FRXZD96X
scope:
  - internal/serve/templates/components.html
  - internal/serve/static/js/prep-copy.js
  - internal/serve/static/css/components.css
---

On the issue detail page the icon stays visible, since the hiding rule is scoped to `.row`. `<prep-copy>` copies on a click of `button` or `code`; the clipboard-rejected fallback is unchanged.
