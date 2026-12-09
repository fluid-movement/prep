---
type: decision
title: The project switch is derived from the page's section and trail
description: pageDef.Section ("issues" or "knowledge") marks the current tab.
date: "2026-12-09"
issue: 01M9DW4RY7ENMM7PC74J4AJZBY
scope:
  - internal/serve/pages.go
---

The project address is the href of the trail's second step, or "./" when the trail has none (the project page). This lets issue, entry and knowledge pages keep their files untouched.
