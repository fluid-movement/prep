---
type: decision
title: Rules 1-9 are scans over a nesting-aware CSS walk
description: cssWalk returns each declaration with its selector chain (so :hover, heading selectors and @media (prefers-reduced-motion) are real checks), strips comments and skips strings; scanner self-tests guard against accidental matches.
date: "2026-12-10"
issue: 01M9FBM0GE7F757CYNDKXAV5GF
scope:
  - internal/serve/enforce_test.go
---

Rule 1: per-file borderAllowed allowlist with reasons, stale entries fail; it covers the chevrons in section.css, group.css and records.css plus header.css, keyboard.css, live.css, prose.css and gallery.css beyond the review's list. Rule 2: no color-mix outside tokens.css (gallery.css excepted for swatch tints). Rules 3-4: font-size only var(--text-*), font-weight only the three weight tokens, font shorthand only inherit; headings sized only in base.css and prose.css (keyboard.css h2 override removed). Rule 5: radii --radius-* or 0; box-shadow only --shadow-float (keyboard.css, live.css), a 0 0 0 var(--stroke) ring, none, or the selected row's inset accent bar; the segmented inner radius is now --radius-1. Rule 6: CSS content only ASCII and ·; template text outside {{ }} has no ▸▾◆◇| or non-ASCII. Rule 7: data-tone selectors only in prop, glyph, alert, note and table-bar. Rule 8: underline needs :hover except in prose.css. Rule 9: transitions and animations take only --duration-*; every --duration-* has a 0ms reduced-motion override; animating files set animation: none under reduced motion.
