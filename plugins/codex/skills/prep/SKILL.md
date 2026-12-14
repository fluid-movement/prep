---
name: prep
description: Work on issues tracked by prep (.prep/ in the repository). Use when the user mentions an issue ID, asks what to work on next, or asks to define, enrich, implement or complete an issue.
---

# prep

This repository tracks its work with prep: issues and knowledge live in `.prep/`. If no session hook did, run `prep prime` at session start. Run `prep guide <id>` for the issue you work on, and `prep --help` for commands; `prep uninstall` only when asked.

Workflow rules:
- Settle the requirement with the user before defining an issue.
- Ready means another agent without this conversation could do the work.
- Implementer and checker are passes: when another agent will check, the implementer logs "Implemented, ready for check" and stops; working alone, check in a separate pass against the criteria and the Definition of Done, then complete.
- To hand an issue off, run `prep brief <id> --out`, then start a subagent or another harness with the one-line prompt "Read .prep/local/handoff/<id>/brief.md and follow it exactly. It tells you where to write your report." Import the report with `prep handback <id>`; if the agent returned it as its answer, pipe it verbatim into `prep handback <id> --report -` (never ask it to work around a refusal, nor write it yourself). For a separate checker pass, run `prep brief <id> --check --out`, point the prompt at `check-brief.md`, check knowledge updates and other tracker-only Definition of Done items yourself, then run `prep handback <id> --check`. Agents make no prep calls; the orchestrator keeps the records. Working alone, use `prep guide <id>`. Delegate when it pays, not for one small issue.
- Before changing code, find decisions with prep knowledge find <area>; follow them, or record a new decision with prep decide --supersedes <id> first.
- Record a decision with prep decide when made, including one the user states, with its reason; name an issue, the narrowest --scope that covers the code, or --project-wide. Small implementation choices need no record.
- Read and write records only through prep commands, never the files; search knowledge with prep knowledge find, read with prep knowledge show.
- `prep list --view <v>` with filters returns the intersection of both. Text `prep list` without --view or --state starts from the first saved view; `--state all` or --json shows all.
- Give parallel implementers separate worktrees.
- Run live evals only with the user's OK.
- Keep command output short; never read back a saved output file.
- Give lookups across several knowledge entries to a small-model subagent, and pass these rules on. Implementers and checkers follow their brief instead.

## Codex integration

Apply the session hook’s `PREP_SESSION` and `PREP_ACTOR=codex` only to prep CLI invocations. Leave other shell commands unchanged so approved command prefixes still match. Hooks attribute ordinary tool activity directly from event payloads without changing tool permissions. If hooks are disabled or untrusted, run `prep prime` and follow this skill manually.
