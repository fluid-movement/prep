---
type: finding
title: Gallery rows had to get distinct knowledge ids
description: The gallery renders the same entries in both themes.
date: "2026-12-09"
issue: 01M9DW4S988N6P651A8JZTR052
---

The new k- ids repeated and failed the existing "gallery repeats row IDs" test. I made the entry hrefs theme-specific in gallery.go (`e.Href += th`).
