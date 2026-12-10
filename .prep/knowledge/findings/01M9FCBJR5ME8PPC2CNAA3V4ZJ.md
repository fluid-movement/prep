---
type: finding
title: The doubled gutter was the live morph nesting a second main
description: Idiomorph.morph(main, incomingMain, {morphStyle:"innerHTML"}) treats the incoming main as a child of the old one, nesting main.frame.page inside main.frame.page after the first view event (timing-dependent).
date: "2026-12-10"
issue: 01M9FBKQHGQS6SV4NDCMMH2MKA
---

Fixed with morphStyle "outerHTML", pinned by a string test in behaviour_test.go. Before: overview first non-background pixel at x=33 or 65 (6 of 10 shots doubled). After: 10 of 10 shots each of tree and overview at 1440 and 800 show x=33 and x=25.
