package serve

import (
	"net/http"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

type galleryTheme struct {
	Name string
	Rows []rowData
	// List block: the issue list's groups.
	Groups []group
	// Detail is the rail, the checklist, the timeline and the knowledge
	// entry line.
	Detail galleryDetail
}

// galleryDetail is the sample data of the detail and knowledge components.
type galleryDetail struct {
	Rail        rail
	Checklist   checklist
	Timeline    timeline
	KnowEntries []knowEntry
	Records     records
	Meta        metaLine
}

type galleryPage struct {
	Crumbs    []crumb
	Themes    []galleryTheme
	States    []badge
	Kinds     []badge
	Priority  []badge
	Tags      []string
	Notes     []note
	Progress  []progress
	Segmented segmented
	Section   section
	Sections  []section
	Filter    projectPage
	Alerts    []note
	Time      time.Time
	// CopyShort is the copy action of a board row: the tail of the ID shows.
	CopyShort copyID
	Prose     string
	// List block: every glyph of the sprite.
	Glyphs []glyph
	// The site header, the project switch, the project table and its
	// segmented bars.
	Header   headerBar
	Switch   []tab
	Projects []projectRow
	Bars     []tableBar
	// Empties are the empty states: not found, nothing in progress, no
	// filter match.
	Empties []empty
}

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
	g.Progress = []progress{{0, 4}, {2, 4}, {4, 4}} // the ring at 0, 50 and 100 percent
	sample := func(id, title string, depth int, ctx bool, st string) rowData {
		return rowData{
			ID: id, Href: "#", Title: title, Depth: depth, Context: ctx,
			State: badge{st, st}, Kind: badge{"code", "kind"}, Tags: []string{"web"},
		}
	}
	decorated := func(r rowData) rowData {
		r.decorate()
		return r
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
	// Each theme gets its own rows, so the page has no duplicate IDs.
	for _, th := range []string{"light", "dark"} {
		var rows []rowData
		for _, r := range []rowData{parent, stale, hi, hover, done, ctx} {
			r.ID += "-" + th
			rows = append(rows, decorated(r))
		}
		g.Themes = append(g.Themes, galleryTheme{Name: th, Rows: rows})
	}
	// List block: the glyphs and the board's rows and groups, per theme.
	for _, st := range stateNames {
		g.Glyphs = append(g.Glyphs, glyph{string(st), string(st)})
	}
	g.Glyphs = append(g.Glyphs, glyph{"blocked", "blocked"}, glyph{"priority-critical", "critical priority"}, glyph{"priority-high", "high priority"}, glyph{"priority-low", "low priority"})
	board := func(r rowData, st string, age time.Duration) rowData {
		r.State = badge{st, st}
		r.Age = time.Now().Add(-age)
		r.decorate()
		return r
	}
	for i, th := range []string{"light", "dark"} {
		mk := func(id, title, st string, age time.Duration) rowData {
			return board(sample(id+"-"+th, title, 0, false, st), st, age)
		}
		blocked := mk("01GALLERYBLOCKED00000000000", "A blocked issue", "open", 26*time.Hour)
		blocked.StateGlyph = glyph{"blocked", "blocked"}
		crit := mk("01GALLERYCRITICAL0000000000", "A critical issue", "in-progress", 5*time.Minute)
		crit.PriorityGlyph = &glyph{"priority-critical", "critical priority"}
		crit.Progress = &progress{1, 3}
		low := mk("01GALLERYLOW0000000000000", "A low priority issue", "ready", 3*24*time.Hour)
		low.PriorityGlyph = &glyph{"priority-low", "low priority"}
		high := mk("01GALLERYHIGHBOARD00000000", "A high priority issue", "defined", 40*24*time.Hour)
		high.PriorityGlyph = &glyph{"priority-high", "high priority"}
		open := mk("01GALLERYOPENBOARD00000000", "An open issue", "open", 9*time.Hour)
		doneRow := mk("01GALLERYDONEBOARD00000000", "A done issue", "done", 400*time.Hour)
		dropped := mk("01GALLERYDROPPED000000000", "A dropped issue", "dropped", 900*time.Hour)
		grouped := groupRows([]rowData{crit, low, high, open, blocked, doneRow, dropped}, "-"+th)
		grouped[len(grouped)-2].Collapsed = false // one resolved group shown open
		g.Themes[i].Groups = grouped
	}
	g.Segmented = segmented{Label: "Saved views", Items: []segItem{{"Unresolved", "#", "5", true}, {"All", "#", "319", false}}}
	g.Section = section{"Requirement", markdown("Text of a section with a [link](01M4AAAAAAAAAAAAAAAAAAAAAA).\n\n- [x] A task.", links{base: "/p/gallery/"})}
	g.Filter = projectPage{View: "All", Q: "web"}
	g.Prose = strings.Repeat("Prose keeps a readable line length however wide the window is. ", 6)
	g.Time = time.Date(2026, 1, 2, 9, 30, 0, 0, time.UTC)
	g.CopyShort = copyID{ID: "01GALLERYCOPYSHORT0000000", Head: "01GALLERYCOPYSHORT0", Tail: "000000"}
	g.Alerts = []note{{"Something failed to load.", "error"}, {"Heads up.", "warning"}}
	g.Switch = []tab{{"Issues", "#", true}, {"Knowledge", "#", false}}
	g.Header = headerBar{Crumbs: []crumb{{"Projects", "/"}, {"prep", "#"}}, Switch: g.Switch}
	g.Projects = []projectRow{
		{Name: "prep", Href: "#", Root: "/work/prep", Issues: 309, InProgress: 3, Ready: 12, Last: g.Time,
			Bar: barFor(240, 3, 66)},
		{Name: "stale", Href: "#", Root: "/work/stale", Issues: 3, Ready: 1, Failed: "not found at /work/stale", Bar: barFor(0, 0, 3)},
		{Name: "broken", Href: "#", Root: "/work/gone", Err: "not found at /work/gone"},
	}
	g.Bars = []tableBar{barFor(3, 1, 2), barFor(5, 0, 0), barFor(0, 0, 0)}
	g.Empties = []empty{
		{Title: "No issue 01M9 in prep.", Action: &crumb{"Back to the issues of prep", "#"}},
		overviewPage{Ready: 2}.ActiveEmpty(),
		*projectPage{Key: "gallery", View: "All", Q: "web"}.Empty(),
	}
	g.Crumbs = []crumb{{"Projects", "/"}, {"prep", "#"}}
	for i, th := range []string{"light", "dark"} {
		g.Themes[i].Detail = galleryDetailFor("-"+th, g.Time)
	}
	s.render(w, http.StatusOK, "gallery", "Gallery", g)
}

// galleryDetailFor builds the sample data of the rail, the checklist, the
// timeline and the knowledge entry line; suffix keeps their ids unique per
// theme.
func galleryDetailFor(suffix string, at time.Time) (d galleryDetail) {
	d.Rail = rail{
		Facts: []railFact{
			{Label: "Tags", Tags: []string{"web", "design"}},
			{Label: "ID", Copy: "01GALLERYRAILID00000000000"},
			{Label: "Claimed", Text: "by agent", At: &at},
		},
		Notes: []note{{"stale", "error"}},
		Groups: []railGroup{
			{ID: "rail-parent" + suffix, Title: "Parent", Links: []railLink{func() railLink {
				l := issueLink("A parent issue", "#", domain.StateInProgress)
				l.Progress = &progress{1, 3}
				return l
			}()}},
			{ID: "rail-children" + suffix, Title: "Children", Progress: &progress{2, 4}, Links: []railLink{
				issueLink("A child issue", "#", domain.StateDone),
				issueLink("An open child", "#", domain.StateOpen),
				issueLink("A dropped child", "#", domain.StateDropped),
			}},
			{ID: "rail-knowledge" + suffix, Title: "Knowledge", Links: []railLink{{Title: "A decision", Href: "#"}}},
		},
	}
	for k := range 7 {
		d.Rail.Groups[1].Links = append(d.Rail.Groups[1].Links, issueLink("Another child, number "+string(rune('1'+k))+", with a title long enough to be cut at the end of its line", "#", domain.StateReady))
	}
	d.Checklist = checklist{IDSuffix: suffix, Title: "Acceptance", Progress: progress{1, 3}, Items: []checkItem{
		{Text: inlineMarkdown("**1.** A met criterion with `code`.", links{base: "/p/gallery/"}), Checked: true},
		{Text: inlineMarkdown("**2.** A criterion not yet met.", links{base: "/p/gallery/"})},
		{Text: inlineMarkdown("**3.** A third criterion, with a [link](01M4AAAAAAAAAAAAAAAAAAAAAA).", links{base: "/p/gallery/"})},
	}}
	var events []timeEvent
	for k := range 7 {
		events = append(events, timeEvent{At: at.Add(-time.Duration(k) * time.Hour), Text: inlineMarkdown("An event with `code` in its text, number "+string(rune('1'+k))+".", links{base: "/p/gallery/"})})
	}
	events[1] = timeEvent{At: events[1].At, Block: true, Text: markdown("An event of several lines:\n\n- first\n- second", links{base: "/p/gallery/"})}
	d.Timeline = timeline{IDSuffix: suffix, Preamble: markdown("Text before the first dated event.", links{base: "/p/gallery/"}), Recent: events[:recentEvents], Older: events[recentEvents:]}
	d.KnowEntries = []knowEntry{
		{ID: "k-gallery-decision" + suffix, Href: "#", Title: "A decision", Kind: badge{"decision", "kind"}, Glyph: kindGlyph("decision"),
			Desc: inlineMarkdown("Why it was made, with `code` in the text.", links{base: "/p/gallery/"}), Tags: []string{"web", "design", "serve"},
			Note: &note{"superseded", "muted"}, Date: &at},
		{ID: "k-gallery-finding" + suffix, Href: "#", Title: "A finding", Label: "Supersedes", Kind: badge{"finding", "kind"}, Glyph: kindGlyph("finding"),
			Desc: inlineMarkdown("What was found.", links{base: "/p/gallery/"})},
	}
	d.Meta = metaLine{Props: []badge{{"in-progress", "in-progress"}, {"code", "kind"}, {"high", "priority-high"}}, Age: &at}
	d.Records = records{IDSuffix: suffix, Items: []record{
		{ID: "rec-gallery-decision" + suffix, Kind: "decision", Title: "A decision taken in the issue", Body: markdown("Why it was made, with `code` and a [link](01M4AAAAAAAAAAAAAAAAAAAAAA).", links{base: "/p/gallery/"})},
		{ID: "rec-gallery-finding" + suffix, Kind: "finding", Title: "A finding made on the way", Body: markdown("What was found.", links{base: "/p/gallery/"})},
	}}
	return d
}

// crumbs is the gallery's own trail: the container it is in.
func (galleryPage) crumbs() []crumb { return []crumb{{"Projects", "/"}} }
