package serve

import (
	"html/template"
	"net/http"

	"github.com/fluid-movement/prep/internal/view"
)

type entryPage struct {
	ProjectName, ProjectHref string
	Title, Description, ID   string
	Kind                     badge
	Notes                    []note
	Scope                    []string
	Relations                []entryRow
	Issues                   []rowData
	Body                     template.HTML
}

func (p entryPage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}, {"Knowledge", p.ProjectHref + "k/"}}
}

// entryView serves one entry: its facts, the records it supersedes or is
// superseded by, the issues that cite it, then its text.
func (s *Server) entryView(w http.ResponseWriter, r *http.Request) {
	e, t, _, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	bpath := "/" + r.PathValue("path")
	ent := t.Knowledge[bpath]
	if ent == nil {
		s.notFoundMsg(w, "No knowledge entry "+bpath+" in "+e.Name+".")
		return
	}
	base := projectHref(e.Key)
	p := entryPage{
		ProjectName: e.Name, ProjectHref: base, Title: ent.Title, Description: ent.Description, ID: ent.ID,
		Kind: badge{ent.Type, "kind"}, Scope: ent.Scope,
		Body: markdown(ent.Body, links{base: base, from: bpath}),
	}
	if ent.Status != "" {
		p.Notes = append(p.Notes, note{ent.Status, "muted"})
	}
	if ent.Outcome {
		p.Notes = append(p.Notes, note{"outcome", "muted"})
	}
	if ent.Superseded {
		p.Notes = append(p.Notes, note{"superseded", "muted"})
	}
	for _, rel := range view.RecordLinks(t, ent) {
		if re := t.Knowledge[rel.Path]; re != nil {
			p.Relations = append(p.Relations, entryRowFor(base, re, rel.Label))
		}
	}
	for _, id := range view.EntryIssues(t, ent) {
		if t.Issues[id] != nil {
			p.Issues = append(p.Issues, rowFor(t, base, id, 0, false))
		}
	}
	s.render(w, http.StatusOK, "entry", ent.Title, p)
}
