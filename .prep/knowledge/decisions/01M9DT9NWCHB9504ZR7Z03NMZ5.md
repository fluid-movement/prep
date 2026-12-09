---
type: decision
title: The measure applies to `.prose` and `.section`
description: 'Rule `.prose, .section { max-inline-size: var(--measure) }` in base.css, not in components.css.'
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
scope:
  - internal/serve/static/css/base.css
---

Lists, cards and the filter use the full frame. `.section` is limited too because limiting only its body left a full-width box around 75ch text (seen in a screenshot). The entry page's description paragraph became `.prose entry-lede` so it gets the measure; the description inside list rows is unchanged. The measure is in `ch` of the 15px sans font, about 710px.
