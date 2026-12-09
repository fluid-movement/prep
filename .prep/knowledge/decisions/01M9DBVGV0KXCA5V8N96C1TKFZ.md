---
type: decision
title: 'prep serve frontend: no framework, a modern CSS design system'
description: 'User decision 2026-12-09. Server-rendered html/template, plain CSS and plain JS (ES modules), embedded with go:embed, no build step; the only third-party asset is vendored idiomorph (0BSD); Content-Security-Policy script-src ''self''. Datastar was rejected (needs unsafe-eval, key features in a paid tier), htmx for its v4 churn. CSS is a design system in cascade layers (reset, tokens, base, components, utilities) with custom-property tokens in three tiers: primitives generated from internal/palette''s eight tokens per theme plus scales, semantic roles (including a page background per theme, defined by the web stylesheet), and component tokens; light-dark() and color-scheme, color-mix() or relative colors, native nesting, logical properties, container queries, :has(); no inline styles, no vendor prefixes, evergreen browsers only. Interactive parts are native custom elements (prep-copy, prep-live). /_prep/gallery shows every component variant in both themes, as the TUI gallery does. Folds are native details elements kept through morphs, not in the URL.'
date: "2026-12-09"
issue: 01M9DBTND53BS34QRNR3EE5PM5
scope:
  - internal/serve/**
---


