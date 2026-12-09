package serve

import (
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"net/url"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

// The structs below are the inputs of the component templates
// (templates/c/<name>.html). Page view models live next to their handlers in
// page_<name>.go and hold only what the page template reads.

type badge struct{ Text, Tone string }

type note struct{ Text, Tone string }

type progress struct{ Done, Total int }

type tab struct {
	Label, Href string
	Current     bool
}

// crumb is one step of the breadcrumb trail; the last one is the current page
// and may have no Href.
type crumb struct{ Label, Href string }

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

// DomID is the element id of the row: the issue's ID, or k-<hash> of the
// entry (page, relation label and title) for a knowledge row.
func (r rowData) DomID() string {
	if r.ID != "" {
		return r.ID
	}
	if r.Href == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(r.Href + "\x00" + r.Label + "\x00" + r.Title))
	return "k-" + hex.EncodeToString(sum[:])[:12]
}

type card struct {
	Key, Name, Root, Href, Err string
	// Failed is the error of the last load when older data is shown.
	Failed string
	Total  int
	Counts []badgeCount
}

// DomID is the element id of the card: p-<key>.
func (c card) DomID() string {
	if c.Key == "" {
		return ""
	}
	return "p-" + c.Key
}

type badgeCount struct {
	State badge
	N     int
}

type section struct {
	Title string
	Body  template.HTML
}

// timeFact is a stored time shown as an absolute timestamp; the browser
// formats it as a relative time.
type timeFact struct {
	Label string
	At    time.Time
}

// entryRow is a knowledge entry as a row of a list: the shared row, without
// an ID.
type entryRow = rowData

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

// entryHref is the page of the bundle entry at bpath (a bundle path such as
// /decisions/ID.md) in the project at base.
func entryHref(base, bpath string) string {
	segs := strings.Split(strings.TrimPrefix(bpath, "/"), "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return base + "k/" + strings.Join(segs, "/")
}

func entryRowFor(base string, e *domain.Entry, label string) entryRow {
	r := entryRow{Label: label, Title: e.Title, Href: entryHref(base, e.Path), Description: e.Description, Kind: badge{e.Type, "kind"}}
	if e.Superseded {
		r.Note = &note{"superseded", "muted"}
	}
	return r
}
