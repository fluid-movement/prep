---
type: decision
title: okf link resolution is exported as okf.ResolveLink
description: The rule (absolute targets stay, others are joined to the source entry's directory, then cleaned) moved unchanged out of parseEntry so serve uses the same rule.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
scope:
  - internal/okf/okf.go
---

Behaviour of parseEntry is unchanged.
