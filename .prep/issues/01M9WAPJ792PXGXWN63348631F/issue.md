---
title: 'Block manual version tags: repo PreToolUse hook and AGENTS.md rule pointing to just release'
kind: code
tags:
  - release
  - workflow
---

Agents must release through `just release <version>` (which now gates on green CI, decision 01M9W9W26ERFYF06AT9J55Y9DF), not by tagging by hand.

Do it at the repository level, not in prep's own before-tool hook: that hook ships to every project and is context-only by design (decision 01M75E72G0RXQGVJMYR74QF4T9).

- Add `.claude/settings.json` with a PreToolUse hook on the Bash tool that runs a script `.claude/hooks/no-manual-tag.sh` (tracked, executable, POSIX sh, reads the hook JSON on stdin; jq may be assumed but fail open if the command cannot be parsed).
- The script denies (exit 2 with a message on stderr, or the JSON permissionDecision deny form Claude Code supports) a Bash command that creates or pushes a version tag by hand: `git tag` with a `v<digit>` name, or `git push` naming a `v<digit>` tag or `--tags`/`--follow-tags`. The message says: use `just release <version>`, which checks CI first, then push as it prints. Do not block `git tag -l/--list/-d`, `git push origin main`, or `just release ...` itself.
- AGENTS.md "Work and decisions": add a line that releases go only through `just release`, never `git tag v*` by hand.
- Test the script with a small shell test or `just` recipe covering the allowed and denied commands (a `tests`-style script under .claude/hooks or a justfile recipe `hooks-test`), and run it from `just ci`.
- Out of scope: prep's own hook code, release.yml.

## Open questions
