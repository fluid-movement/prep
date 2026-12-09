---
type: decision
title: Two columns come from a container query on the detail, not the viewport
description: The .detail element is the container and the grid switches at 56rem (main at --measure, rail 18rem); the rail is sticky only in that layout.
date: "2026-12-09"
issue: 01M9DW4S3NHKZQF4S9YGAJX4ZX
scope:
  - internal/serve/static/css/layout/detail.css
---

The component also appears in the narrow gallery, so the container width is what matters.
