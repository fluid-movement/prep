---
type: decision
title: What the token test checks
description: '`TestComponentsUseRoleAndComponentTokensOnly` scans every stylesheet except `tokens.css`.'
date: "2026-12-09"
issue: 01M9DW4SERHMMWC4WHTTEE070J
scope:
  - internal/serve/enforce_test.go
---

It forbids `var(--p-` and `var(--state-`. It also forbids literal font-weight and line-height, and px/rem/ch literals in border, outline, box-shadow, inline/block-size, grid-template-columns and flex. `@container` and `@media` preludes are exempt, because custom properties cannot be used in them.
`TestNoTokenIsUnused` requires every custom property defined in prep.css or `gallery.css` to be read through `var()` or by a script.
