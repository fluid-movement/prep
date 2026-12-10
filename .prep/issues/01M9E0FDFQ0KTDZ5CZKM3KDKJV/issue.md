---
title: 'Web UI round 4: a uniform, modern look'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
tags:
  - serve
  - design
priority: high
---

The web UI follows one quiet, modern design language: one neutral fill ladder instead of hairlines, a lighter type scale (16px root, 14px/500 rows, 15px prose, three weights), radii by elevation, accent only for focus and in-progress, no pills, a calmer header and toolbar, a tinted property rail, records folded on the detail page, and consistency rules enforced by tests.

The design is in .prep/local/design/serve-ux4/ (gitignored, read from the main checkout): ux-review.md (review, per-area patterns), research.md, target.md (refinements, settled), mockup.html and shots/. Work is split into children: A foundation first, then B lists, C detail, D overview and states in parallel, then E enforcement and final pass.

## Open questions
