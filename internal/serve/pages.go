package serve

import (
	"bytes"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/view"
)

// pageSet is the layout, the components and one page's content.
type pageSet struct{ t *template.Template }

var pageNames = []string{"overview", "project", "issue", "knowledge", "entry", "notfound", "gallery"}

// funcs build component data inside templates.
var funcs = template.FuncMap{
	"note": func(text, tone string) note { return note{text, tone} },
}

func parsePages() (map[string]*pageSet, error) {
	out := map[string]*pageSet{}
	for _, n := range pageNames {
		t, err := template.New("").Funcs(funcs).ParseFS(assets, "templates/layout.html", "templates/components.html", "templates/"+n+".html")
		if err != nil {
			return nil, err
		}
		out[n] = &pageSet{t}
	}
	return out, nil
}

// page is what the layout renders around a page's content.
type page struct {
	Title string
	Build string
	Body  any
	// Static pages have no live stream.
	Static bool
}

// render executes a page into a buffer first, so a template error is a 500
// and never a half-written page.
func (s *Server) render(w http.ResponseWriter, status int, name, title string, body any) {
	static := name == "notfound" || name == "gallery"
	var buf bytes.Buffer
	if err := s.pages[name].t.ExecuteTemplate(&buf, "layout", page{Title: title, Build: s.cfg.Build, Body: body, Static: static}); err != nil {
		s.cfg.Log.Printf("render %s: %v", name, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type notFoundPage struct{ Message string }

func (s *Server) notFoundMsg(w http.ResponseWriter, msg string) {
	s.render(w, http.StatusNotFound, "notfound", "Not found", notFoundPage{Message: msg})
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.notFoundMsg(w, "There is nothing at "+r.URL.Path+".")
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	s.cfg.Log.Printf("serve: %v", err)
	http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
}

// ---- view models ----

// badge, tag, note and the other component structs are the data the named
// component templates take.
type badge struct{ Text, Tone string }

type note struct{ Text, Tone string }

type progress struct{ Done, Total int }

type tab struct {
	Label, Href string
	Current     bool
}

type rowData struct {
	ID, Href, Title string
	// Label and Description belong to knowledge entries (a relation's
	// label, the entry's summary); issue rows leave them empty.
	Label, Description string
	// Preview forces a row state in the gallery ("hover").
	Preview  string
	Depth    int
	Context  bool
	State    badge
	Kind     badge
	Priority *badge
	Tags     []string
	Note     *note
	Progress *progress
}

type card struct {
	Key, Name, Root, Href, Err string
	// Failed is the error of the last load when older data is shown.
	Failed string
	Total  int
	Counts []badgeCount
}

type badgeCount struct {
	State badge
	N     int
}

type section struct {
	Title string
	Body  template.HTML
}

// rowFor builds an issue's row from the domain's facts.
func rowFor(t *domain.Tree, base, id string, depth int, context bool) rowData {
	i := t.Issues[id]
	r := rowData{
		ID: id, Href: base + "i/" + url.PathEscape(id), Title: i.Title, Depth: depth, Context: context,
		State: badge{string(t.State(id)), string(t.State(id))}, Kind: badge{string(i.Kind), "kind"}, Tags: i.Tags,
	}
	if i.Priority != "" {
		r.Priority = &badge{string(i.Priority), "priority-" + string(i.Priority)}
	}
	switch {
	case len(t.Children(id)) > 0:
		p := t.ChildProgress(id)
		r.Progress = &progress{p.Done + p.Dropped, p.Total}
	case t.Stale(id):
		r.Note = &note{"stale", "error"}
	case t.Blocked(id):
		r.Note = &note{"blocked", "warning"}
	}
	return r
}

// ---- overview ----

type overviewPage struct{ Cards []card }

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	es, err := s.entries()
	if err != nil {
		s.fail(w, err)
		return
	}
	var cards []card
	for _, e := range es {
		c := card{Key: e.Key, Name: e.Name, Root: e.Root, Href: projectHref(e.Key)}
		t, err := s.read(w, e.Root)
		if t == nil {
			if err != nil {
				c.Err = err.Error()
			}
			cards = append(cards, c)
			continue
		}
		if err != nil {
			c.Failed = err.Error()
		}
		counts := map[domain.State]int{}
		for id := range t.Issues {
			counts[t.State(id)]++
			c.Total++
		}
		for _, st := range stateNames {
			if n := counts[st]; n > 0 {
				c.Counts = append(c.Counts, badgeCount{badge{string(st), string(st)}, n})
			}
		}
		cards = append(cards, c)
	}
	s.render(w, http.StatusOK, "overview", "prep", overviewPage{Cards: cards})
}

func projectHref(key string) string { return "/p/" + url.PathEscape(key) + "/" }

// ---- project: the issue list ----

type projectPage struct {
	Name, Root, Err string
	// Failed is the error of the last load when the last good data is shown.
	Failed       string
	Tabs         []tab
	View, Q      string
	Flat         bool
	LayoutToggle tab
	Count, Shown int
	Rows         []rowData
	FilterErr    string
}

// lookup finds a project or writes the not-found page.
func (s *Server) lookup(w http.ResponseWriter, key string) (entry, *domain.Tree, error, bool) {
	e, ok, err := s.find(key)
	if err != nil {
		s.fail(w, err)
		return e, nil, nil, false
	}
	if !ok {
		s.notFoundMsg(w, "No project has the key "+key+".")
		return e, nil, nil, false
	}
	t, err := s.read(w, e.Root)
	var de *domain.Error
	if errors.As(err, &de) && de.Code == domain.ErrNotFound {
		s.notFoundMsg(w, de.Message)
		return e, nil, nil, false
	}
	return e, t, err, true
}

func (s *Server) projectPage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	base := projectHref(e.Key)
	data := projectPage{Name: e.Name, Root: e.Root}
	if t == nil {
		if loadErr != nil {
			data.Err = loadErr.Error()
		}
		s.render(w, http.StatusOK, "project", e.Name, data)
		return
	}
	if loadErr != nil {
		data.Failed = loadErr.Error()
	}
	q := r.URL.Query()
	views := view.Views(t.Project.Config)
	cur := view.DefaultView(t.Project.Config)
	for _, v := range views {
		if v.Name == q.Get("view") {
			cur = v
		}
	}
	data.View, data.Q, data.Flat = cur.Name, strings.TrimSpace(q.Get("q")), q.Get("flat") == "1"
	href := func(view string, flat bool) string {
		v := url.Values{"view": {view}}
		if data.Q != "" {
			v.Set("q", data.Q)
		}
		if flat {
			v.Set("flat", "1")
		}
		return base + "?" + v.Encode()
	}
	for _, v := range views {
		data.Tabs = append(data.Tabs, tab{Label: v.Name, Href: href(v.Name, data.Flat), Current: v.Name == cur.Name})
	}
	if data.Flat {
		data.LayoutToggle = tab{Label: "Show as tree", Href: href(cur.Name, false)}
	} else {
		data.LayoutToggle = tab{Label: "Show flat", Href: href(cur.Name, true)}
	}
	res, err := view.Rows(t, view.Query{Flags: cur.Flags, Filter: data.Q, Tree: !data.Flat})
	data.Count = res.Count
	if err != nil {
		data.FilterErr = err.Error()
	}
	for _, row := range res.Rows {
		data.Rows = append(data.Rows, rowFor(t, base, row.ID, row.Depth, row.Context))
	}
	data.Shown = len(data.Rows)
	s.render(w, http.StatusOK, "project", e.Name, data)
}

// ---- issue detail ----

type issuePage struct {
	ProjectName, ProjectHref string
	Row                      rowData
	Title                    string
	Stale, Blocked           bool
	Parent                   *rowData
	Children                 []rowData
	Knowledge                []entryRow
	Sections                 []section
	Times                    []timeFact
	Failed                   string
}

// timeFact is a stored time shown as an absolute timestamp; the browser
// formats it as a relative time.
type timeFact struct {
	Label string
	At    time.Time
}

func (s *Server) issuePage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	if t == nil {
		msg := ""
		if loadErr != nil {
			msg = loadErr.Error()
		}
		s.render(w, http.StatusOK, "project", e.Name, projectPage{Name: e.Name, Root: e.Root, Err: msg})
		return
	}
	id := r.PathValue("id")
	d := view.IssueDetail(t, id)
	if d == nil {
		s.notFoundMsg(w, "No issue "+id+" in "+e.Name+".")
		return
	}
	base := projectHref(e.Key)
	p := issuePage{ProjectName: e.Name, ProjectHref: base, Title: d.Title, Row: rowFor(t, base, id, 0, false)}
	if par := t.Issues[id].Parent; par != "" && t.Issues[par] != nil {
		pr := rowFor(t, base, par, 0, false)
		p.Parent = &pr
	}
	for _, c := range t.Children(id) {
		p.Children = append(p.Children, rowFor(t, base, c, 0, false))
	}
	for _, e := range d.Knowledge {
		p.Knowledge = append(p.Knowledge, entryRowFor(base, e, ""))
	}
	if loadErr != nil {
		p.Failed = loadErr.Error()
	}
	if c := t.Issues[id].Claim; c != nil {
		p.Times = append(p.Times, timeFact{"Claimed", c.At})
	}
	if res := t.Issues[id].Resolution; res != nil {
		p.Times = append(p.Times, timeFact{"Resolved", res.At})
	}
	for _, sec := range d.Sections {
		p.Sections = append(p.Sections, section{sec.Title, markdown(sec.Body, links{base: base, from: sec.Base})})
	}
	s.render(w, http.StatusOK, "issue", d.Title, p)
}

// ---- gallery ----

type galleryTheme struct {
	Name    string
	Rows    []rowData
	Entries []entryRow
}

type galleryPage struct {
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
		g.Themes = append(g.Themes, galleryTheme{th, rows, entries})
	}
	g.Tabs = []tab{{"All", "#", true}, {"Actionable", "#", false}}
	g.Cards = []card{
		{Name: "prep", Root: "/work/prep", Href: "#", Total: 12, Counts: []badgeCount{{badge{"open", "open"}, 4}, {badge{"done", "done"}, 8}}},
		{Name: "broken", Root: "/work/gone", Href: "#", Err: "not found at /work/gone"},
	}
	g.Section = section{"Requirement", markdown("Text of a section with a [link](01M4AAAAAAAAAAAAAAAAAAAAAA).\n\n- [x] A task.", links{base: "/p/gallery/"})}
	g.Filter = projectPage{View: "All", Q: "web"}
	g.Prose = strings.Repeat("Prose keeps a readable line length however wide the window is. ", 6)
	g.Time = time.Date(2026, 1, 2, 9, 30, 0, 0, time.UTC)
	g.Alerts = []note{{"Something failed to load.", "error"}, {"Heads up.", "warning"}}
	s.render(w, http.StatusOK, "gallery", "Gallery", g)
}
