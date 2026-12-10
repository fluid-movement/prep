package serve

import (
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

// Pct is the share done, in whole percent, for the progress ring's arc.
func (p progress) Pct() int {
	if p.Total <= 0 {
		return 0
	}
	return min(100, p.Done*100/p.Total)
}

// Complete says whether everything is done (the ring turns green).
func (p progress) Complete() bool { return p.Total > 0 && p.Done >= p.Total }

type tab struct {
	Label, Href string
	Current     bool
}

// segItem is one segment of a segmented control: a link to another view of
// the same page; Count is shown quietly after the label.
type segItem struct {
	Label, Href, Count string
	Current            bool
}

// segmented is a segmented control: a few views of one page, as links.
// Label names the nav for assistive technology.
type segmented struct {
	Label string
	Items []segItem
}

// crumb is one step of the breadcrumb trail; the last one is the current page
// and may have no Href.
type crumb struct{ Label, Href string }

type rowData struct {
	ID, Href, Title string
	// Project names the project of an issue on the overview's Active strip;
	// other lists leave it empty.
	Project string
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

	// The fields below fill the row's columns (see decorate): a row leads
	// with a state glyph and ends with a short ID and, on the list, the age
	// of the last activity.
	// Resolved is a done or dropped issue: it shows no priority.
	Resolved bool
	// StateGlyph is the state's glyph, or blocked's when the issue is blocked.
	StateGlyph glyph
	// PriorityGlyph is set only when the priority is not medium.
	PriorityGlyph *glyph
	// Age is the time of the last activity; zero when the records have none.
	Age time.Time
	// IDHead and IDTail split the ID: the tail (the last six characters) is
	// what the row shows, the head is hidden, and both are copied.
	IDHead, IDTail string
}

// copyID is the input of the copy component: the ID that is copied and, for
// a short form, the hidden head and the shown tail of the ID.
type copyID struct{ ID, Head, Tail string }

// CopyID is the row's copy input: the full ID, shown as its tail.
func (r rowData) CopyID() copyID { return copyID{ID: r.ID, Head: r.IDHead, Tail: r.IDTail} }

// glyph is an icon from the inline sprite (templates/c/glyph.html): a state,
// blocked, or a priority ("priority-high"), with its accessible name.
type glyph struct{ Name, Label string }

// group is the issues of one state on the list, under a header that sticks
// while the group scrolls. A collapsed group is a <details> that opens
// without script.
type group struct {
	// ID is the element's id, stable so a live update keeps the fold open.
	ID, State, Name string
	// Title is the name capitalised, for the band of an open group.
	Title     string
	Glyph     glyph
	Count     int
	Collapsed bool
	Rows      []rowData
}

// DomID is the element id of the row: the issue's ID.
func (r rowData) DomID() string { return r.ID }

// DomID is the element id of the project's table row: p-<key>, stable across
// loads so a live morph keeps the row.
func (p projectRow) DomID() string {
	if p.Key == "" {
		return ""
	}
	return "p-" + p.Key
}

type badgeCount struct {
	State badge
	N     int
}

// headerBar is the site header: the crumbs and, on a project page, the
// Issues / Knowledge switch.
type headerBar struct {
	Crumbs []crumb
	Switch []tab
}

// projectRow is one project in the overview table. Err is a project that
// cannot be read at all; Failed is the error of the last load when older
// data is shown.
type projectRow struct {
	Key, Name, Href, Root, Err, Failed string
	Issues, InProgress, Ready          int
	Bar                                tableBar
	// Last is the newest claim, resolution or ready sign-off; zero when the
	// project has none.
	Last time.Time
}

// tableBar is a segmented bar of issue counts: each segment's X and W are in
// issue units, so the SVG viewBox is the total and no widths are computed in
// the browser.
type tableBar struct {
	Label string
	Total int
	// Done and Open are the counts the bar's text names after it.
	Done, Open int
	Segs       []barSeg
}

type barSeg struct {
	Tone string
	X, W int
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
	st := t.State(id)
	r.Resolved = st == domain.StateDone || st == domain.StateDropped
	if i.Priority != "" && !r.Resolved {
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
	r.decorate()
	return r
}

// decorate fills the row's column fields from its facts: the state glyph,
// the priority glyph (none for medium) and the split ID.
func (r *rowData) decorate() {
	r.StateGlyph = glyph{r.State.Text, r.State.Text}
	r.PriorityGlyph = nil
	if r.Priority != nil && r.Priority.Text != string(domain.PriorityMedium) {
		r.PriorityGlyph = &glyph{"priority-" + r.Priority.Text, r.Priority.Text + " priority"}
	}
	c := shortCopyID(r.ID)
	r.IDHead, r.IDTail = c.Head, c.Tail
}

// shortCopyID splits an ID for the copy component: the tail shows, the
// head is copied but kept out of sight.
func shortCopyID(id string) *copyID {
	cut := max(len(id)-shortIDLen, 0)
	return &copyID{ID: id, Head: id[:cut], Tail: id[cut:]}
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

// shortIDLen is how many trailing characters of an ID the board shows.
const shortIDLen = 6

// lastActivity is the time of an issue's newest record: its claim,
// resolution, ready sign-off or newest baseline. With fromID, an issue with
// none was last touched when it was created, which its ID (a ULID) records;
// without, the time is zero.
func lastActivity(i *domain.Issue, fromID bool) time.Time {
	var at time.Time
	later := func(t time.Time) {
		if t.After(at) {
			at = t
		}
	}
	if i.Claim != nil {
		later(i.Claim.At)
	}
	if i.Resolution != nil {
		later(i.Resolution.At)
	}
	if i.Ready != nil {
		later(i.Ready.At)
	}
	if b := i.LatestBaseline(); b != nil {
		later(b.At)
	}
	if at.IsZero() && fromID {
		return ulidTime(i.ID)
	}
	return at
}

// ulidTime is the creation time in a ULID's first ten characters (Crockford
// base32, 48 bits of Unix milliseconds); zero for anything else.
func ulidTime(id string) time.Time {
	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	if len(id) != domain.ULIDLen {
		return time.Time{}
	}
	var ms int64
	for _, c := range id[:10] {
		d := strings.IndexRune(alphabet, c)
		if d < 0 {
			return time.Time{}
		}
		ms = ms<<5 | int64(d)
	}
	return time.UnixMilli(ms).UTC()
}

// boardRow is an issue's row on the list: rowFor plus the age. A blocked
// issue shows the blocked glyph in place of its state's and no "blocked"
// note.
func boardRow(t *domain.Tree, base, id string, depth int, context bool) rowData {
	r := rowFor(t, base, id, depth, context)
	if r.Note != nil && r.Note.Text == "blocked" {
		r.Note = nil
		r.StateGlyph = glyph{"blocked", "blocked"}
	}
	r.Age = lastActivity(t.Issues[id], true)
	return r
}

// groupOrder is the lifecycle order of the list's groups: live work first.
var groupOrder = []domain.State{domain.StateInProgress, domain.StateReady, domain.StateDefined, domain.StateOpen, domain.StateDone, domain.StateDropped}

// groupRows sorts rows (already in the view's order) into one group per
// state, in lifecycle order; empty groups are left out. The resolved states
// are collapsed. idSuffix keeps group ids unique where a page shows two lists.
func groupRows(rows []rowData, idSuffix string) []group {
	var out []group
	for _, st := range groupOrder {
		name := strings.ReplaceAll(string(st), "-", " ")
		g := group{ID: "group-" + string(st) + idSuffix, State: string(st), Name: name, Title: strings.ToUpper(name[:1]) + name[1:], Glyph: glyph{string(st), string(st)}, Collapsed: st == domain.StateDone || st == domain.StateDropped}
		for _, r := range rows {
			if r.State.Text == string(st) {
				g.Rows = append(g.Rows, r)
			}
		}
		if g.Count = len(g.Rows); g.Count > 0 {
			out = append(out, g)
		}
	}
	return out
}

// maxEntryTags is how many tags a knowledge row shows; the rest is a count.
const maxEntryTags = 2

// ShownTags are the first tags of a knowledge row, at most maxEntryTags, so
// a long list of file paths cannot grow the row.
func (k knowEntry) ShownTags() []string { return k.Tags[:min(len(k.Tags), maxEntryTags)] }

// MoreTags is how many tags ShownTags leaves out.
func (k knowEntry) MoreTags() int { return max(len(k.Tags)-maxEntryTags, 0) }
