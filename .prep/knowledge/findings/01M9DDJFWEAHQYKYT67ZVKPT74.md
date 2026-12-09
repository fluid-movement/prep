---
type: finding
title: Raw HTML in records was dropped before this change
description: The current `<pre>` section output showed records as plain text, and goldmark's default drops `<id>` and `<script>` alike.
date: "2026-12-09"
issue: 01M9DBY4XT4ENRYGX8FGXV74C1
---

The fixture test asserts both show as escaped text. The mutation that writes the raw segments unescaped (replacing `util.EscapeHTML` in the raw HTML and HTML block renderers) made TestMarkdownShowsRawHTMLAsText fail with the raw `<script>` and `<div>` in the output. The file was restored afterwards and matches the pre-mutation copy.
