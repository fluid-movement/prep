package serve

import (
	"net/http"

	"github.com/fluid-movement/prep/internal/view"
)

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

func (p issuePage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}}
}

func (s *Server) issuePage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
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
