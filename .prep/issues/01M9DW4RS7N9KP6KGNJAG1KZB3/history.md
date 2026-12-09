- 2026-12-09T17:03:36Z edited by claude-code: depends_on

- 2026-12-09T17:09:52Z claude-code: orchestrate: impl sonnet, check gate-only, wt ../prep-wt/wl

- 2026-12-09T17:17:50Z claude-code: Implemented, ready for check: The project issue list is now a board: issues grouped by state (in-progress, ready, defined, open, then collapsed done and dropped `<details>`) under sticky headers, with state/blocked/priority glyphs from an inline SVG sprite, a short ID and a relative age on every row. Changes are in /Users/andre/coding/tooling/prep-wt/wl, internal/serve only, uncommitted; `go test` in internal/serve passes (temp HOME/XDG). After-screenshots are in .prep/local/design/serve-ux2/after/ (list-light, list-dark, list-all-light, list-all-dark with collapsed groups, gallery-both-themes).

- 2026-12-09T17:17:50Z claude-code: Problems: - Shared-file edits: tokens.css (appended "List" block), gallery.go and gallery.html (my insertions are marked "List block" in Go; in gallery.html the glyph and group sections sit before the card section), filter.html (Flat renamed Tree), serve_test.go (updated the flat/tree params and the full-ID assertion). Expect trivial merge overlaps with the other agents. - Gallery rows' IDs carry a `-light`/`-dark` suffix (unique ids), so their short ID shows that suffix.

- 2026-12-09T17:19:33Z claude-code: gate 3dc37de: vet+test ok, check 0 errors, fmt ok; rebase conflicts with behaviour (row.html DomID, gallery.go) resolved keeping both; separate check skipped (economy)
