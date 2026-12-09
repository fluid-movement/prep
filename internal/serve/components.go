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

	// The fields below belong to the issue list (see boardRow): a board row
	// leads with a state glyph and ends with a short ID and the age of the
	// last activity. Other lists keep the plain row.
	Board bool
	// Resolved is a done or dropped issue: it shows no priority.
	Resolved bool
	// StateGlyph is the state's glyph, or blocked's when the issue is blocked.
	StateGlyph glyph
	// PriorityGlyph is set only when the priority is not medium.
	PriorityGlyph *glyph
	// Age is the time of the last activity; zero when the records have none.
	Age time.Time
	// IDHead and IDTail split the ID: the tail (the last six characters) is
	// what the board shows, the head is hidden, and both are copied.
	IDHead, IDTail string
}

// copyID is the input of the copy component: the ID that is copied and, for
// a short form, the hidden head and the shown tail of the ID.
type copyID struct{ ID, Head, Tail string }

// CopyID is the row's copy input: the full ID, shown as its tail on a
// board row.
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
	Glyph           glyph
	Count           int
	Collapsed       bool
	Rows            []rowData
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
	// Running are up to two of the project's in-progress issues; More counts
	// the rest.
	Running []titleLink
	More    int
	Bar     tableBar
	// Last is the newest claim, resolution or ready sign-off; zero when the
	// project has none.
	Last time.Time
}

// titleLink is an issue's title and its page.
type titleLink struct{ Text, Href string }

// tableBar is a segmented bar of issue counts: each segment's X and W are in
// issue units, so the SVG viewBox is the total and no widths are computed in
// the browser.
type tableBar struct {
	Label string
	Total int
	Segs  []barSeg
}

type barSeg struct {
	Tone string
	X, W int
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

// shortIDLen is how many trailing characters of an ID the board shows.
const shortIDLen = 6

// lastActivity is the time of an issue's newest record: its claim,
// resolution, ready sign-off or newest baseline; an issue with none was last
// touched when it was created, which its ID (a ULID) records.
func lastActivity(i *domain.Issue) time.Time {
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
	if at.IsZero() {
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

// boardRow is an issue's row on the list: rowFor plus the glyphs, the short
// ID and the age. A blocked issue shows the blocked glyph in place of its
// state's and no "blocked" note.
func boardRow(t *domain.Tree, base, id string, depth int, context bool) rowData {
	r := rowFor(t, base, id, depth, context)
	r.Board = true
	r.StateGlyph = glyph{r.State.Text, r.State.Text}
	if r.Note != nil && r.Note.Text == "blocked" {
		r.Note = nil
		r.StateGlyph = glyph{"blocked", "blocked"}
	}
	if r.Priority != nil && r.Priority.Text != string(domain.PriorityMedium) {
		r.PriorityGlyph = &glyph{"priority-" + r.Priority.Text, r.Priority.Text + " priority"}
	}
	r.Age = lastActivity(t.Issues[id])
	cut := max(len(id)-shortIDLen, 0)
	r.IDHead, r.IDTail = id[:cut], id[cut:]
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
		g := group{ID: "g-" + string(st) + idSuffix, State: string(st), Name: string(st), Glyph: glyph{string(st), string(st)}, Collapsed: st == domain.StateDone || st == domain.StateDropped}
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
