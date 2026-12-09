---
type: finding
title: Relative issue links from issue text
description: Issue text is rendered with `from` set to "/".
date: "2026-12-09"
issue: 01M9DVQ6YPFDKYT1F5S849G70D
---

So `.prep/issues/...` cannot go through `okf.ResolveLink` alone: it would become `/.prep/issues/...`. The `.prep/` prefix is therefore stripped explicitly.
Verified by the new tests and the existing serve package tests passing.
