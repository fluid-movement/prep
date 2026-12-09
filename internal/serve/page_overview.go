package serve

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

// overviewPage is the first page: what runs now across projects, then one
// table row per project, the most recently active first.
type overviewPage struct {
	Active []rowData
	Ready  int
	// ReadyIssues are the ready issues the empty "Active now" names and
	// links, newest sign-off first, up to maxReadyShown; ReadyMore counts
	// the rest.
	ReadyIssues []titleLink
	ReadyMore   int
	Projects    []projectRow
}

func (overviewPage) crumbs() []crumb { return []crumb{{"Projects", ""}} }

// maxReadyShown is how many ready issues the empty "Active now" lists.
const maxReadyShown = 5

// readyIssue is a ready issue and when it was signed off, for ordering.
type readyIssue struct {
	at   time.Time
	link titleLink
}

// activeIssue is an in-progress issue and when it was claimed, for ordering.
type activeIssue struct {
	claimed time.Time
	project string
	row     rowData
}

// overviewLoad is one registered project as the overview reads it: its tree,
// or the error that stopped the read (a tree with an error is the last good
// data).
type overviewLoad struct {
	Name, Key, Root string
	Tree            *domain.Tree
	Err             error
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	es, err := s.entries()
	if err != nil {
		s.fail(w, err)
		return
	}
	loads := make([]overviewLoad, 0, len(es))
	for _, e := range es {
		t, err := s.read(w, e.Root)
		loads = append(loads, overviewLoad{Name: e.Name, Key: e.Key, Root: e.Root, Tree: t, Err: err})
	}
	s.render(w, http.StatusOK, "overview", "prep", buildOverview(loads))
}

// buildOverview computes what the overview shows from the loaded projects.
func buildOverview(loads []overviewLoad) overviewPage {
	var page overviewPage
	var active []activeIssue
	var ready []readyIssue
	for _, l := range loads {
		pr := projectRow{Key: l.Key, Name: l.Name, Href: projectHref(l.Key), Root: l.Root}
		t := l.Tree
		if t == nil {
			if l.Err != nil {
				pr.Err = l.Err.Error()
			}
			page.Projects = append(page.Projects, pr)
			continue
		}
		if l.Err != nil {
			pr.Failed = l.Err.Error()
		}
		base := projectHref(l.Key)
		counts := map[domain.State]int{}
		var running []activeIssue
		for id, i := range t.Issues {
			st := t.State(id)
			counts[st]++
			pr.Issues++
			pr.Last = latest(pr.Last, activity(i))
			switch st {
			case domain.StateInProgress:
				row := rowFor(t, base, id, 0, false)
				row.Label = l.Name
				running = append(running, activeIssue{claimed: claimTime(i), project: l.Name, row: row})
			case domain.StateReady:
				pr.Ready++
				ri := readyIssue{link: titleLink{i.Title, base + "i/" + url.PathEscape(id)}}
				if i.Ready != nil {
					ri.at = i.Ready.At
				}
				ready = append(ready, ri)
			}
		}
		slices.SortFunc(running, byClaim)
		pr.InProgress = len(running)
		for _, a := range running {
			if len(pr.Running) == 2 {
				break
			}
			pr.Running = append(pr.Running, titleLink{Text: a.row.Title, Href: a.row.Href})
		}
		pr.More = len(running) - len(pr.Running)
		pr.Bar = barFor(counts[domain.StateDone], counts[domain.StateInProgress],
			counts[domain.StateOpen]+counts[domain.StateDefined]+counts[domain.StateReady])
		page.Ready += pr.Ready
		active = append(active, running...)
		page.Projects = append(page.Projects, pr)
	}
	slices.SortFunc(ready, func(a, b readyIssue) int {
		if c := b.at.Compare(a.at); c != 0 {
			return c
		}
		if c := cmp.Compare(a.link.Text, b.link.Text); c != 0 {
			return c
		}
		return cmp.Compare(a.link.Href, b.link.Href)
	})
	for k, r := range ready {
		if k == maxReadyShown {
			page.ReadyMore = len(ready) - k
			break
		}
		page.ReadyIssues = append(page.ReadyIssues, r.link)
	}
	slices.SortFunc(active, byClaim)
	for _, a := range active {
		page.Active = append(page.Active, a.row)
	}
	slices.SortStableFunc(page.Projects, func(a, b projectRow) int {
		if c := b.Last.Compare(a.Last); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return page
}

// byClaim orders in-progress issues by their claim, newest first; a tie goes
// to the project name, then the title.
func byClaim(a, b activeIssue) int {
	if c := b.claimed.Compare(a.claimed); c != 0 {
		return c
	}
	if c := cmp.Compare(a.project, b.project); c != 0 {
		return c
	}
	return cmp.Compare(a.row.Title, b.row.Title)
}

// claimTime is when an issue was claimed, zero when it has no claim.
func claimTime(i *domain.Issue) time.Time {
	if i.Claim == nil {
		return time.Time{}
	}
	return i.Claim.At
}

// activity is the newest stored time of an issue's claim, resolution or
// ready sign-off.
func activity(i *domain.Issue) time.Time {
	var at time.Time
	if i.Claim != nil {
		at = latest(at, i.Claim.At)
	}
	if i.Resolution != nil {
		at = latest(at, i.Resolution.At)
	}
	if i.Ready != nil {
		at = latest(at, i.Ready.At)
	}
	return at
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// barFor lays out the done, active and open counts of a project as one
// segmented bar; dropped issues are not work and are left out.
func barFor(done, active, open int) tableBar {
	b := tableBar{Total: done + active + open}
	b.Label = fmt.Sprintf("%d done, %d in progress, %d open", done, active, open)
	x := 0
	for _, seg := range []struct {
		tone string
		n    int
	}{{"done", done}, {"active", active}, {"open", open}} {
		if seg.n == 0 {
			continue
		}
		b.Segs = append(b.Segs, barSeg{Tone: seg.tone, X: x, W: seg.n})
		x += seg.n
	}
	return b
}
