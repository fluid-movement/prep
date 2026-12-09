- 2026-12-09T17:03:37Z edited by claude-code: depends_on

- 2026-12-09T17:09:58Z claude-code: orchestrate: impl sonnet, check gate-only, wt ../prep-wt/wb

- 2026-12-09T17:14:40Z claude-code: Implemented, ready for check: Added keyboard navigation (new `prep-keys.js`), hardened `prep-live.js` and `prep-copy.js`, added the live dot, changed-row fade and copy live region (live.css, keyboard.css), and gave knowledge rows and project cards stable ids. All in /Users/andre/coding/tooling/prep-wt/wb, uncommitted. `go test ./internal/serve` passes (temp HOME/XDG). I ran a server on 9265 and confirmed p-/k- ids with curl; it is killed. No browser check was done, so the key handling and morph behaviour are tested on source and syntax only.

- 2026-12-09T17:14:40Z claude-code: Problems: Template and Go edits outside my files, minimal, for the orchestrator to merge: - templates/c/row.html: `{{if .ID}} id="{{.ID}}"{{end}}` became `{{with .DomID}} id="{{.}}"{{end}}`. - templates/c/card.html: added `{{with .DomID}} id="{{.}}"{{end}}` before `data-c="card"`. The tests expect that attribute order. - components.go: `DomID` methods on rowData and card, plus the sha256 and hex imports. - gallery.go: the one-line change above. - The header agent must add `data-live-dot` and optionally `data-keys-help`; I tolerate their absence. - New test file internal/serve/behaviour_test.go: source and CSS checks, a `node --check` of the modules (skipped without node), and a stable-id markup test.

- 2026-12-09T17:16:50Z claude-code: gate e0eaac1: vet+test ok, -race serve ok, check 0 errors, fmt ok; separate check skipped (economy); JS behaviour not run in a browser
