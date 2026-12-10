package serve

import (
	"bytes"
	"errors"
	"html/template"
	"net/http"
	"net/url"

	"github.com/fluid-movement/prep/internal/domain"
)

// pageDef registers a page: its template name and what its frame needs.
type pageDef struct {
	Name string
	// Static pages have no live stream.
	Static bool
	// Sheets are the page-only stylesheets the page links (see pageSheets).
	Sheets []string
	// Section is the project section the header's switch marks current:
	// "issues" or "knowledge". Empty for pages outside a project.
	Section string
	// HeadInContent places the title block at the top of the content's main
	// column (the detail pages), so the title and the rail share a top line.
	HeadInContent bool
}

var pageDefs = []pageDef{
	{Name: "overview"},
	{Name: "project", Section: "issues"},
	{Name: "issue", Section: "issues", HeadInContent: true},
	{Name: "knowledge", Section: "knowledge"},
	{Name: "entry", Section: "knowledge", HeadInContent: true},
	{Name: "notfound", Static: true},
	{Name: "gallery", Static: true, Sheets: []string{"gallery"}},
}

// pageSet is the layout, the components and one page's content.
type pageSet struct {
	def pageDef
	t   *template.Template
}

// funcs build component data inside templates.
var funcs = template.FuncMap{
	"note": func(text, tone string) note { return note{text, tone} },
	"last": func(i int, s []crumb) bool { return i == len(s)-1 },
	// copyid is the copy component's input for an ID shown in full.
	"copyid": func(id string) copyID { return copyID{ID: id} },
}

func parsePages() (map[string]*pageSet, error) {
	out := map[string]*pageSet{}
	for _, d := range pageDefs {
		t, err := template.New("").Funcs(funcs).ParseFS(assets, "templates/layout.html", "templates/c/*.html", "templates/"+d.Name+".html")
		if err != nil {
			return nil, err
		}
		out[d.Name] = &pageSet{d, t}
	}
	return out, nil
}

// page is what the layout renders around a page's content.
type page struct {
	Title  string
	Build  string
	Body   any
	Header headerBar
	Static bool
	Sheets []string
	// HeadInContent: the content places the title block (pageDef).
	HeadInContent bool
}

// projectSwitch is the Issues / Knowledge switch of a project page. The
// project's address is the href of the trail's project step; a page whose
// trail has none (the project page itself) links relative to itself.
func projectSwitch(section string, trail []crumb) []tab {
	if section == "" {
		return nil
	}
	base := "./"
	if len(trail) >= 2 && trail[1].Href != "" {
		base = trail[1].Href
	}
	return []tab{
		{Label: "Issues", Href: base, Current: section == "issues"},
		{Label: "Knowledge", Href: base + "k/", Current: section == "knowledge"},
	}
}

// crumbed is a page model that builds its breadcrumb trail.
type crumbed interface{ crumbs() []crumb }

// render executes a page into a buffer first, so a template error is a 500
// and never a half-written page.
func (s *Server) render(w http.ResponseWriter, status int, name, title string, body any) {
	ps := s.pages[name]
	p := page{Title: title, Build: s.cfg.Build, Body: body, Static: ps.def.Static, Sheets: ps.def.Sheets, HeadInContent: ps.def.HeadInContent}
	var trail []crumb
	if c, ok := body.(crumbed); ok {
		trail = c.crumbs()
	}
	section := ps.def.Section
	if nf, ok := body.(notFoundPage); ok && nf.Project != nil {
		section = nf.Section
	}
	p.Header = headerBar{Crumbs: trail, Switch: projectSwitch(section, trail)}
	var buf bytes.Buffer
	if err := ps.t.ExecuteTemplate(&buf, "layout", p); err != nil {
		s.cfg.Log.Printf("render %s: %v", name, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// notFoundPage is the page for something missing. Project is the project it
// was looked up in, when it is known: the crumbs keep it and Back links to
// its issues or knowledge; otherwise Back links to the projects.
type notFoundPage struct {
	Message string
	Project *crumb
	Back    crumb
	// Section is the project section the page was looked up in, for the
	// header's nav pills.
	Section string
}

func (p notFoundPage) crumbs() []crumb {
	c := []crumb{{"Projects", "/"}}
	if p.Project != nil {
		c = append(c, *p.Project)
	}
	return c
}

func (s *Server) notFoundMsg(w http.ResponseWriter, msg string) {
	s.render(w, http.StatusNotFound, "notfound", "Not found", notFoundPage{Message: msg, Back: crumb{"Back to the projects", "/"}})
}

// notFoundIn is the not-found page for something missing in a known project;
// section is "issues" or "knowledge", the list Back links to.
func (s *Server) notFoundIn(w http.ResponseWriter, e entry, section, msg string) {
	base := projectHref(e.Key)
	back := crumb{"Back to the issues of " + e.Name, base}
	if section == "knowledge" {
		back = crumb{"Back to the knowledge of " + e.Name, base + "k/"}
	}
	s.render(w, http.StatusNotFound, "notfound", "Not found", notFoundPage{Message: msg, Project: &crumb{e.Name, base}, Back: back, Section: section})
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.notFoundMsg(w, "There is nothing at "+r.URL.Path+".")
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	s.cfg.Log.Printf("serve: %v", err)
	http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
}

func projectHref(key string) string { return "/p/" + url.PathEscape(key) + "/" }

// lookup finds a project and its data for a page of that project. It writes
// the response itself, and reports false, when there is no such project,
// when its records are not found, or when it has no data to show (the
// "project unavailable" page, the one path for every project page). With data
// and a load error it returns both: the page shows the last good data.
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
	if t == nil {
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		s.render(w, http.StatusOK, "project", e.Name, projectPage{Name: e.Name, Root: e.Root, Err: msg})
		return e, nil, err, false
	}
	return e, t, err, true
}
