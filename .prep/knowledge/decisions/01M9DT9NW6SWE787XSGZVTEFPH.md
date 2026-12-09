---
type: decision
title: One `.frame` class for header, banners and page
description: '`.frame` is `inline-size: min(100%, var(--page-max))`, `margin-inline: auto`, `padding-inline: var(--page-gutter)`.'
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/static/css/base.css
---

The site header, the banner container and `<main>` all carry it, so the wordmark lines up with the content. `prep-live { display: block; }`. The live-status and live-notice moved into a `.frame.banners` container that is sticky (the sticky moved from `.live-status`, which would no longer stick inside a short parent) and hidden when both children are hidden.
