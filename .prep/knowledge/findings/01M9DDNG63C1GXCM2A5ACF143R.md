---
type: finding
title: Zombie children look alive
description: A killed helper child of the test process stays a zombie, and kill(pid, 0) succeeds on it, until it is reaped.
date: "2026-12-09"
issue: 01M9DBZ8GRK6V0GD01FWE735HM
---

The test helpers reap with a goroutine.
