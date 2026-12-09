package serve

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/view"
)

// entryHref is the page of the bundle entry at bpath (a bundle path such as
// /decisions/ID.md) in the project at base.
func entryHref(base, bpath string) string {
	segs := strings.Split(strings.TrimPrefix(bpath, "/"), "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return base + "k/" + strings.Join(segs, "/")
}

// entryRow is a knowledge entry as a row of a list.
type entryRow struct {
	Label, Title, Href, Description string
	Kind                            badge
	Note                            *note
}

func entryRowFor(base string, e *domain.Entry, label string) entryRow {
	r := entryRow{Label: label, Title: e.Title, Href: entryHref(base, e.Path), Description: e.Description, Kind: badge{e.Type, "kind"}}
	if e.Superseded {
		r.Note = &note{"superseded", "muted"}
	}
	return r
}

// ---- knowledge list ----

type knowledgePage struct {
	ProjectName, ProjectHref string
	Entries                  []entryRow
}

// knowledgeList shows the decisions and findings, in the order the TUI's
// knowledge screen lists them, superseded ones left out as the TUI does by
// default.
func (s *Server) knowledgeList(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	if loadErr != nil {
		s.render(w, http.StatusOK, "project", e.Name, projectPage{Name: e.Name, Root: e.Root, Err: loadErr.Error()})
		return
	}
	base := projectHref(e.Key)
	paths, err := view.KnowledgePaths(t, "--type decision,finding", false)
	if err != nil {
		s.fail(w, err)
		return
	}
	data := knowledgePage{ProjectName: e.Name, ProjectHref: base}
	for _, p := range paths {
		data.Entries = append(data.Entries, entryRowFor(base, t.Knowledge[p], ""))
	}
	s.render(w, http.StatusOK, "knowledge", e.Name+" knowledge", data)
}

// ---- knowledge entry ----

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

// entryView serves one entry: its facts, the records it supersedes or is
// superseded by, the issues that cite it, then its text.
func (s *Server) entryView(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	if loadErr != nil {
		s.render(w, http.StatusOK, "project", e.Name, projectPage{Name: e.Name, Root: e.Root, Err: loadErr.Error()})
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
