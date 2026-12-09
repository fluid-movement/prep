---
type: decision
title: Header is a template shared with the gallery, not a component
description: '"site-header" is defined in layout.html so the gallery calls the same markup, and it needs no components/*.css file under the one-component-one-file rule.'
date: "2026-12-09"
issue: 01M9DW4RY7ENMM7PC74J4AJZBY
scope:
  - internal/serve/templates/layout.html
---

Its CSS lives in layout/header.css.
