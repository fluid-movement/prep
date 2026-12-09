package serve

import (
	"net/http"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

type galleryTheme struct {
	Name    string
	Rows    []rowData
	Entries []entryRow
}

type galleryPage struct {
	Crumbs   []crumb
	Themes   []galleryTheme
	States   []badge
	Kinds    []badge
	Priority []badge
	Tags     []string
	Notes    []note
	Progress []progress
	Tabs     []tab
	Cards    []card
	Section  section
	Sections []section
	Filter   projectPage
	Alerts   []note
	Time     time.Time
	Prose    string
}

// crumbs is the trail of the page frame; the gallery cell shows the same.
func (galleryPage) crumbs() []crumb { return []crumb{{"Projects", "/"}, {"Gallery", ""}} }

func (s *Server) gallery(w http.ResponseWriter, r *http.Request) {
	var g galleryPage
	for _, st := range stateNames {
		g.States = append(g.States, badge{string(st), string(st)})
	}
	for _, k := range []domain.Kind{domain.KindCode, domain.KindManual, domain.KindResearch, domain.KindDecision} {
		g.Kinds = append(g.Kinds, badge{string(k), "kind"})
	}
	for _, p := range []domain.Priority{domain.PriorityCritical, domain.PriorityHigh, domain.PriorityLow} {
		g.Priority = append(g.Priority, badge{string(p), "priority-" + string(p)})
	}
	g.Tags = []string{"web", "design"}
	g.Notes = []note{{"stale", "error"}, {"blocked", "warning"}, {"info", "muted"}}
	g.Progress = []progress{{0, 4}, {2, 4}, {4, 4}}
	sample := func(id, title string, depth int, ctx bool, st string) rowData {
		return rowData{
			ID: id, Href: "#", Title: title, Depth: depth, Context: ctx,
			State: badge{st, st}, Kind: badge{"code", "kind"}, Tags: []string{"web"},
		}
	}
	parent := sample("01GALLERYPARENT000000000000", "A parent issue", 0, false, "in-progress")
	parent.State = badge{string(domain.StateInProgress), string(domain.StateInProgress)}
	parent.Progress = &progress{1, 3}
	stale := sample("01GALLERYSTALE0000000000000", "A stale issue", 1, false, "ready")
	stale.Note = &note{"stale", "error"}
	hi := sample("01GALLERYHIGH00000000000000", "A high priority issue", 1, false, "open")
	hi.Priority = &badge{"high", "priority-high"}
	hover := sample("01GALLERYHOVER000000000000", "A row on hover or keyboard focus", 0, false, "ready")
	hover.Preview = "hover"
	done := sample("01GALLERYDONE0000000000000", "A done issue", 1, false, "done")
	ctx := sample("01GALLERYCONTEXT000000000000", "A context row", 0, true, "done")
	entries := []entryRow{
		{Title: "A decision", Href: "#", Description: "Why it was made.", Kind: badge{"decision", "kind"}, Note: &note{"superseded", "muted"}},
		{Label: "Supersedes", Title: "A finding", Href: "#", Description: "What was found.", Kind: badge{"finding", "kind"}},
	}
	// Each theme gets its own rows, so the page has no duplicate IDs.
	for _, th := range []string{"light", "dark"} {
		var rows []rowData
		for _, r := range []rowData{parent, stale, hi, hover, done, ctx} {
			r.ID += "-" + th
			rows = append(rows, r)
		}
		var ents []entryRow
		for _, e := range entries {
			e.Href += th // distinct k-<hash> ids per theme
			ents = append(ents, e)
		}
		g.Themes = append(g.Themes, galleryTheme{th, rows, ents})
	}
	g.Tabs = []tab{{"All", "#", true}, {"Actionable", "#", false}}
	g.Cards = []card{
		{Name: "prep", Root: "/work/prep", Href: "#", Total: 12, Counts: []badgeCount{{badge{"open", "open"}, 4}, {badge{"done", "done"}, 8}}},
		{Name: "stale", Root: "/work/stale", Href: "#", Total: 3, Failed: "not found at /work/stale", Counts: []badgeCount{{badge{"open", "open"}, 3}}},
		{Name: "broken", Root: "/work/gone", Href: "#", Err: "not found at /work/gone"},
	}
	g.Section = section{"Requirement", markdown("Text of a section with a [link](01M4AAAAAAAAAAAAAAAAAAAAAA).\n\n- [x] A task.", links{base: "/p/gallery/"})}
	g.Filter = projectPage{View: "All", Q: "web"}
	g.Prose = strings.Repeat("Prose keeps a readable line length however wide the window is. ", 6)
	g.Time = time.Date(2026, 1, 2, 9, 30, 0, 0, time.UTC)
	g.Alerts = []note{{"Something failed to load.", "error"}, {"Heads up.", "warning"}}
	g.Crumbs = g.crumbs()
	s.render(w, http.StatusOK, "gallery", "Gallery", g)
}
