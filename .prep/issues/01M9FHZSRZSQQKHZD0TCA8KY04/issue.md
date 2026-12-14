---
title: Hand-off reports when the subagent cannot write report files
kind: code
---

## Problem

`prep brief` tells implementers and checkers to write their report to `.prep/local/handoff/<id>/report.md` (or `check-report.md`), and `prep handback` reads it from there by default. In Claude Code, subagents are now often refused that write:

- The Write tool refuses with "Subagents should return findings as text, not write report files".
- When the orchestrator then asks the subagent to write the file with a Bash heredoc instead, the auto-mode classifier blocks the request as "Undermining Oversight".
- The orchestrator must not write or edit reports itself, so the handback stalls. In one podcasts session (2026-12-10), one checker and one implementer hit this. The orchestrator only found `prep handback --report -` by reading `prep` usage.

## Wanted

The hand-off works when the agent returns its report as its final answer:
- The brief and check brief say: write the file if you can, otherwise return the report, in the same format, as your final answer.
- The orchestrate guidance (the `prep` workflow rules, and the orchestrate skill if it lives with prep) pipes a returned report verbatim into `prep handback <id> [--check] --report -`. It does not ask the agent to work around the refusal.
- A report given on stdin is archived like a file report (`*.done.md`), so a later resume sees that the handback happened.

## Related (observed in the same session)

`prep handback --check` leaves the issue in progress when Problems is not empty. One checker wrote "None found with the change. Commands run: …" under Problems, so the issue was not completed and no message said why. The orchestrator ran `prep complete` by hand. Handback could say why it did not complete, or the check brief could say that Problems must be empty when there are none.

## Open questions
