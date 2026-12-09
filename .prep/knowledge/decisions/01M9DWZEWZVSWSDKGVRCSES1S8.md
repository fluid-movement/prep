---
type: decision
title: Board rows only on the project list; other pages keep the old row
description: The sprite is included by project.html and gallery.html, not layout.html (owned by another agent), so `<use>` would be empty elsewhere.
date: "2026-12-09"
issue: 01M9DW4RS7N9KP6KGNJAG1KZB3
scope:
  - internal/serve/components.go
  - internal/serve/templates/c/row.html
---

rowData.Board (set by boardRow) switches c-row to the new layout (state glyph, kind, priority glyph, age, short ID); issue/entry/knowledge pages still get the badge layout and full-ID c-copy. When layout.html includes `{{template "glyph-sprite"}}` once, the other pages can set Board and the sprite can leave project.html/gallery.html.
