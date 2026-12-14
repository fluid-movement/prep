---
type: decision
title: Skill size cap forced trimming other rules
description: skill.md is capped at 2700 bytes and was at 2698 before the addition.
date: "2026-12-14"
issue: 01M9FHZSRZSQQKHZD0TCA8KY04
scope:
  - internal/cli/rules.md
  - internal/cli/skill.md
---

Other workflow rules were shortened, keeping their meaning; it is now 2684 bytes. TestSkillContainsRules passes.
