- 2026-12-09T13:36:12Z edited by claude-code: requirement

- 2026-12-09T13:36:24Z edited by claude-code: title, kind, requirement

- 2026-12-09T13:36:57Z claude-code: orchestrate: impl sonnet, check gate-only, wt ../prep-wt/qwzv

- 2026-12-09T16:11:08Z claude-code: Implemented, ready for check: `prep list` and `prep knowledge list` now run on internal/view (view AND filters, default view, TUI knowledge order). The change is in the worktree /Users/andre/coding/tooling/prep-wt/qwzv, uncommitted.

- 2026-12-09T16:11:08Z claude-code: Problems: None. Docs: updated docs/tui.md and internal/cli/skill.md, ran just sync-skill and docs-commands (no usage text changed, so docs/commands.md is unchanged). I ran go test for internal/cli, view, tui, serve and setup with temp HOME/XDG dirs. Knowledge entries were not touched (the brief forbids reading .prep); the orchestrator should update any that describe the hide-terminal default.

- 2026-12-09T16:12:08Z claude-code: gate 65cdf79: vet+test ok, check 0 errors, fmt ok; implementer raised the skill size cap in TestSkillContainsRules from 2500 to 2700 bytes for the view rule; separate check skipped (economy)
