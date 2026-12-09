---
title: 'Web UI round 3: cleanup and enforcement hardening'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DY8PJWQVQ4J64JRM93X6SY
  - 01M9DY8PQD38MRHKEGC5HWNHS6
tags:
  - serve
  - design
---

## Requirement

The web UI's code has no dead or duplicated pieces left from the parallel round, history parsing keeps all text and renders valid HTML, and the enforcement tests cannot be satisfied by accident (comments, substrings, missing ids).

## Open questions
