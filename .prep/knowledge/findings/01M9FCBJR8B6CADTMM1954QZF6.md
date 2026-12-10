---
type: finding
title: Palette accent, success and warning text miss 4.5:1 on the new light fills
description: 'Light theme: accent on --fill-hover 4.32, --fill-active 4.06, --flash 4.12; success on --fill-active 4.23, --flash 4.30; warning on --fill-active 4.25, --flash 4.32.'
date: "2026-12-10"
issue: 01M9FBKQHGQS6SV4NDCMMH2MKA
---

Dark passes. The palette is shared with the TUI, so it was not changed; contrast_test.go lists the 7 pairs in knownBelow, failing if one starts to pass. Until the palette darkens, chromatic text must not sit on hover, selected or flash backgrounds in the light theme.
