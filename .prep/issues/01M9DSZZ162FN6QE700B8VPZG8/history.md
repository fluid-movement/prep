- 2026-12-09T16:26:07Z claude-code: orchestrate: impl sonnet, check gate-only, wt ../prep-wt/zg8

- 2026-12-09T16:30:59Z claude-code: Implemented, ready for check: Every serve page now renders inside one layout frame owned by `layout.html` and one width rule in `base.css`; the change is in the working tree of /Users/andre/coding/tooling/prep-wt/zg8 (internal/serve), uncommitted. Screenshots at 1440 and 2560 are in /Users/andre/coding/tooling/prep/.prep/local/design/serve-look/after/ (`<page>-<width>.png`, dark theme, for overview, list, issue, kb, entry, notfound, plus gallery-1440.png). Tests run: `go test` in internal/serve only, with HOME and XDG dirs set to a temp dir; it passes and gofmt is clean.

- 2026-12-09T16:30:59Z claude-code: Problems: - Knowledge entries that describe the serve CSS were not updated: I may not touch `.prep`. The one to update is the "prep serve frontend" decision (or a new one): one frame, `--page-max`, `--measure`, the `crumbs`/`head`/`content` page contract. - Screenshots are dark theme only, taken with Zen headless (no Chrome installed). The daemon on 9239 was not touched; my server on 9251, the browser profiles and temp dirs were removed.

- 2026-12-09T16:32:14Z claude-code: gate e79c6e5: vet+test ok, check 0 errors, fmt ok; gallery conflict with contrast resolved keeping both; separate check skipped (economy); after-shots dark only
