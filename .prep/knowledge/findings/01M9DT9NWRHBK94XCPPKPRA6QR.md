---
type: finding
title: The not-found page shows "disconnected" in the screenshot
description: notfound-2560.png shows the red "disconnected" banner.
date: "2026-12-09"
issue: 01M9DSZZ162FN6QE700B8VPZG8
---

The banner is a hidden `<p>` that prep-live.js unhides when its stream fails, and a 404 route has no stream. I did not change this; it is existing behaviour that is now visible in the frame width.
