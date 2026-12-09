---
type: decision
title: Gallery shows the frame and the measure
description: A `frame-ruler` (`data-c="frame"`) fills the frame, and a prose paragraph (`data-c="measure"`, text from `galleryPage.Prose`) shows the measure.
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/templates/gallery.html
  - internal/serve/pages.go
---

They are not `c-*` templates; the gallery test asserts both data-c values explicitly.
