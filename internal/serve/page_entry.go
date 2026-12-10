package serve

import (
	"html/template"
	"net/http"
	"net/url"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/view"
)

type entryPage struct {
	ProjectName, ProjectHref string
	Title                    string
	Failed                   string
	Meta                     metaLine
	Lede                     template.HTML
	Relations                []knowEntry
	Body                     template.HTML
	Rail                     rail
}

func (p entryPage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}}
}

// entryView serves one entry: its text with its description as the lede,
// the records it supersedes or is superseded by, and in the rail its facts
// and the issues that cite it.
func (s *Server) entryView(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	bpath := "/" + r.PathValue("path")
	ent := t.Knowledge[bpath]
	if ent == nil {
		s.notFoundIn(w, e, "knowledge", "No knowledge entry "+bpath+" in "+e.Name+".")
		return
	}
	base := projectHref(e.Key)
	l := links{base: base, from: bpath}
	p := entryPage{
		ProjectName: e.Name, ProjectHref: base, Title: ent.Title,
		Lede: inlineMarkdown(ent.Description, l),
		Body: markdown(dropHeading(ent.Body, ent.Title), l),
	}
	if loadErr != nil {
		p.Failed = loadErr.Error()
	}
	p.Rail = entryRail(t, base, ent)
	p.Meta = entryMeta(ent)
	for _, rel := range view.RecordLinks(t, ent) {
		if re := t.Knowledge[rel.Path]; re != nil {
			k := knowEntryFor(base, re)
			k.Label = rel.Label
			p.Relations = append(p.Relations, k)
		}
	}
	s.render(w, http.StatusOK, "entry", ent.Title, p)
}

// entryMetaTags is how many scope tags the line under an entry's title names.
const entryMetaTags = 2

// entryMeta is the line under an entry's title: its kind, its scope (the rail
// has all of it) and its date.
func entryMeta(ent *domain.Entry) metaLine {
	m := metaLine{Props: []badge{{ent.Type, "kind"}}, Tags: ent.Scope}
	if len(m.Tags) > entryMetaTags {
		m.Tags, m.More = m.Tags[:entryMetaTags], len(ent.Scope)-entryMetaTags
	}
	if ent.Date != "" {
		m.Age = entryDate(ent.Date)
	}
	return m
}

// entryRail is the entry's facts: its kind, scope, record ID, notes, and
// the issues that cite it.
func entryRail(t *domain.Tree, base string, ent *domain.Entry) rail {
	var r rail
	if len(ent.Scope) > 0 {
		r.Facts = append(r.Facts, railFact{Label: "Scope", Tags: ent.Scope})
	}
	if ent.ID != "" {
		r.Facts = append(r.Facts, railFact{Label: "ID", Copy: ent.ID})
	}
	if ent.Status != "" {
		r.Notes = append(r.Notes, note{ent.Status, "muted"})
	}
	if ent.Outcome {
		r.Notes = append(r.Notes, note{"outcome", "muted"})
	}
	if ent.Superseded {
		r.Notes = append(r.Notes, note{"superseded", "muted"})
	}
	var refs []railLink
	for _, id := range view.EntryIssues(t, ent) {
		if i := t.Issues[id]; i != nil {
			refs = append(refs, issueLink(i.Title, base+"i/"+url.PathEscape(id), t.State(id)))
		}
	}
	if len(refs) > 0 {
		r.Groups = append(r.Groups, railGroup{ID: "rail-referenced", Title: "Referenced by", Links: refs})
	}
	return r
}

// knowEntryFor is a knowledge entry as a line of a list.
func knowEntryFor(base string, e *domain.Entry) knowEntry {
	k := knowEntry{
		ID: anchorID(e.Path), Href: entryHref(base, e.Path), Title: e.Title,
		Kind: badge{e.Type, "kind"}, Glyph: kindGlyph(e.Type), Tags: e.Scope,
		Desc: flattenInline(e.Description, links{base: base, from: e.Path}),
	}
	if e.Superseded {
		k.Note = &note{"superseded", "muted"}
	}
	if e.Date != "" {
		k.Date = entryDate(e.Date)
	}
	return k
}
