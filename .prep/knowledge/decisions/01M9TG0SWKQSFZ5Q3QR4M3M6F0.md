---
type: decision
title: A hand-off report may be returned as the agent's answer and piped into handback
description: When a subagent cannot write its report file (Claude Code refuses it), it returns the report in the same format as its final answer, and the orchestrator pipes it verbatim into prep handback <id> [--check] --report -, which archives it as *.done.md. The orchestrator never asks the agent to work around the refusal and never writes the report itself. Refines the hand-off by brief decisions; the file stays the default.
date: "2026-12-14"
issue: 01M9FHZSRZSQQKHZD0TCA8KY04
scope:
  - internal/cli/handback.go
  - internal/domain/brief.go
---


