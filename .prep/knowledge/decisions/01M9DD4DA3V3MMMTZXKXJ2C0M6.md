---
type: decision
title: One stylesheet, built at start from embedded layer files plus generated primitives
description: '`static/css/<layer>.css` is wrapped in `@layer <name> { ...'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
scope:
  - internal/serve/assets.go
  - internal/serve/static/css/*
---

}` and joined into `/_prep/static/prep.css?v=<build>`. The layer order is declared first. This avoids `@import`, so the ?v= versioning applies to everything. The tokens layer starts with primitives generated from `palette.Resolve` (`--p-<token>: light-dark(<light hex>, <dark hex>)`) and `--state-<state>` from `palette.StateToken`. Dark is the palette named `default` and light is `light`. The page background literal is in tokens.css (the web stylesheet's own role, per the decision); no other color literal exists.
