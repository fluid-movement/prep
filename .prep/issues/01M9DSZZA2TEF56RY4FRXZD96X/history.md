- 2026-12-09T16:26:00Z edited by claude-code: depends_on

- 2026-12-09T16:32:16Z claude-code: orchestrate: impl sonnet, check gate-only, wt ../prep-wt/d96x

- 2026-12-09T16:34:49Z claude-code: Implemented, ready for check: Issue and knowledge rows now share one dense `c-row` component (title leads, ID/state/metadata quiet, icon copy action on hover and focus, clicking the ID copies); the "disconnected" banner no longer shows on static pages (not-found, gallery). Changes are uncommitted in /Users/andre/coding/tooling/prep-wt/d96x (internal/serve only). Screenshots: .prep/local/design/serve-look/after/d96x-gallery-1440.png (both themes, all row states) and d96x-list-1440.png.

- 2026-12-09T16:34:49Z claude-code: Problems: - Knowledge entries describing the row/copy behaviour were not updated, because I may not read .prep. - Tests run: `go test .` in internal/serve (passes), with new tests TestRowsHaveNoPermanentCopyButtonAndShareOneRowShape and TestStaticPagesHaveNoLiveStream. The element's behaviour is tested on the served JS source and the markup, not in a JS runtime. - The list screenshot (d96x-list-1440.png) was not viewed. Dark mode is shown only in the gallery.

- 2026-12-09T16:35:57Z claude-code: gate f74e185: vet+test ok, check 0 errors, fmt ok; orchestrator viewed d96x-list-1440.png (dense rows, title leads); separate check skipped (economy)
