package serve

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

// issueIn is an issue whose state follows from its records: open, defined,
// ready, in progress (claimed on a ready baseline) or done.
func issueIn(id, title, state string, at time.Time) *domain.Issue {
	i := &domain.Issue{ID: id, Title: title, Kind: domain.KindCode}
	switch state {
	case "defined":
		i.Baselines = []domain.Baseline{{Name: "b1", At: at}}
	case "ready":
		i.Baselines = []domain.Baseline{{Name: "b1", At: at}}
		i.Ready = &domain.Ready{By: "a", At: at, Baseline: "b1"}
	case "in-progress":
		i.Baselines = []domain.Baseline{{Name: "b1", At: at}}
		i.Ready = &domain.Ready{By: "a", At: at, Baseline: "b1"}
		i.Claim = &domain.Claim{By: "a", At: at}
	case "done":
		i.Resolution = &domain.Resolution{Outcome: domain.OutcomeDone, By: "a", At: at}
	case "dropped":
		i.Resolution = &domain.Resolution{Outcome: domain.OutcomeDropped, By: "a", At: at}
	}
	return i
}

func treeOf(issues ...*domain.Issue) *domain.Tree {
	return domain.NewTree(domain.Project{}, issues, nil, nil)
}

var day = time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)

func TestOverviewTableSortsByLastActivityAndCountsStates(t *testing.T) {
	quiet := treeOf(issueIn("q1", "Quiet ready", "ready", day))
	busy := treeOf(
		issueIn("b1", "Claimed first", "in-progress", day.Add(1*time.Hour)),
		issueIn("b2", "Claimed second", "in-progress", day.Add(2*time.Hour)),
		issueIn("b3", "Claimed third", "in-progress", day.Add(3*time.Hour)),
		issueIn("b4", "Ready one", "ready", day),
		issueIn("b5", "Finished", "done", day.Add(4*time.Hour)),
		issueIn("b6", "Defined", "defined", day),
		issueIn("b7", "Dropped", "dropped", day.Add(9*time.Hour)),
	)
	page := buildOverview([]overviewLoad{
		{Name: "quiet", Key: "quiet", Root: "/q", Tree: quiet},
		{Name: "none", Key: "none", Root: "/n", Tree: treeOf()},
		{Name: "busy", Key: "busy", Root: "/b", Tree: busy},
	})
	var order []string
	for _, p := range page.Projects {
		order = append(order, p.Name)
	}
	if strings.Join(order, ",") != "busy,quiet,none" {
		t.Fatalf("projects are not sorted by last activity, newest first, empty last: %v", order)
	}
	b := page.Projects[0]
	if b.InProgress != 3 {
		t.Fatalf("in progress %d, want 3", b.InProgress)
	}
	if len(page.Active) != 3 || page.Active[0].Title != "Claimed third" || page.Active[1].Title != "Claimed second" {
		t.Errorf("active rows are not the newest claims first: %+v", page.Active)
	}
	if b.Ready != 1 || b.Issues != 7 {
		t.Errorf("ready %d, issues %d; want 1, 7", b.Ready, b.Issues)
	}
	if !b.Last.Equal(day.Add(9 * time.Hour)) {
		t.Errorf("last activity %v, want the drop at 18:00 (a drop is activity too)", b.Last)
	}
	// Done 1, active 3, open 2 (ready and defined); dropped is left out.
	want := []barSeg{{"done", 0, 1}, {"active", 1, 3}, {"open", 4, 2}}
	if b.Bar.Total != 6 || len(b.Bar.Segs) != 3 {
		t.Fatalf("bar %+v", b.Bar)
	}
	for i, seg := range want {
		if b.Bar.Segs[i] != seg {
			t.Errorf("segment %d = %+v, want %+v", i, b.Bar.Segs[i], seg)
		}
	}
	if page.Ready != 2 {
		t.Errorf("ready across projects = %d, want 2 (one in busy, one in quiet)", page.Ready)
	}
}

func TestOverviewActiveNowListsEveryInProgressIssueWithItsProject(t *testing.T) {
	page := buildOverview([]overviewLoad{
		{Name: "one", Key: "one", Root: "/1", Tree: treeOf(issueIn("a", "Older", "in-progress", day), issueIn("c", "Idle", "open", day))},
		{Name: "two", Key: "two", Root: "/2", Tree: treeOf(issueIn("b", "Newer", "in-progress", day.Add(time.Hour)))},
	})
	if len(page.Active) != 2 {
		t.Fatalf("active rows %d, want 2", len(page.Active))
	}
	if page.Active[0].Title != "Newer" || page.Active[0].Project != "two" || page.Active[1].Title != "Older" || page.Active[1].Project != "one" {
		t.Errorf("active rows are not newest claim first with their project: %+v", page.Active)
	}
	if page.Active[0].Href != "/p/two/i/b" {
		t.Errorf("active row href %q", page.Active[0].Href)
	}
}

func TestOverviewEmptyStateSaysNothingRunsAndHowManyAreReady(t *testing.T) {
	page := buildOverview([]overviewLoad{
		{Name: "a", Key: "a", Root: "/a", Tree: treeOf(issueIn("r1", "R", "ready", day), issueIn("r2", "S", "ready", day))},
	})
	if len(page.Active) != 0 || page.Ready != 2 {
		t.Fatalf("active %d, ready %d", len(page.Active), page.Ready)
	}
	s, _ := newServer(t)
	w := httptest.NewRecorder()
	s.render(w, 200, "overview", "prep", page)
	body := w.Body.String()
	for _, want := range []string{`data-c="empty"`, `Nothing in progress`, `2 ready.`, `Ready next`} {
		if !strings.Contains(body, want) {
			t.Errorf("empty state lacks %q:\n%s", want, body)
		}
	}
}

func TestOverviewRendersOneTableRowPerProjectWithItsPathInATitle(t *testing.T) {
	page := buildOverview([]overviewLoad{
		{Name: "prep", Key: "prep", Root: "/work/prep", Tree: treeOf(issueIn("a", "Running", "in-progress", day))},
		{Name: "gone", Key: "gone", Root: "/work/gone", Err: errors.New("not found at /work/gone")},
		{Name: "stale", Key: "stale", Root: "/work/stale", Tree: treeOf(issueIn("s", "Old", "open", day)), Err: errors.New("disk on fire")},
	})
	s, _ := newServer(t)
	w := httptest.NewRecorder()
	s.render(w, 200, "overview", "prep", page)
	body := w.Body.String()
	for _, want := range []string{
		`<table>`,
		`<a href="/p/prep/" title="/work/prep">prep</a>`,
		`<a class="row-title" href="/p/prep/i/a">Running</a>`,
		`<span class="table-tally">`,
		`<svg class="table-bar" data-c="table-bar"`,
		`<rect data-tone="active"`,
		`<p class="alert" data-c="failed" data-tone="warning"`,
		`not found at /work/gone`,
		`<time data-c="time"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("overview lacks %q", want)
		}
	}
	if n := strings.Count(body, "<tr"); n != 4 {
		t.Errorf("table has %d rows, want the header and one row per project (4)", n)
	}
	if strings.Contains(body, `<p class="subtle">/work`) || strings.Contains(body, `class="card-root"`) {
		t.Error("the path is still shown as a line of its own")
	}
}

func TestProjectSwitchMarksTheSectionAndLinksTheOther(t *testing.T) {
	trail := []crumb{{"Projects", "/"}, {"prep", "/p/prep/"}}
	got := projectSwitch("knowledge", trail)
	want := []tab{{Label: "Issues", Href: "/p/prep/"}, {Label: "Knowledge", Href: "/p/prep/k/", Current: true}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("switch on knowledge = %+v", got)
	}
	// The project page has no project step; its links are relative to it.
	here := projectSwitch("issues", []crumb{{"Projects", "/"}})
	if len(here) != 2 || here[0].Href != "./" || here[0].Current != true || here[1].Href != "./k/" {
		t.Errorf("switch on the project page = %+v", here)
	}
	if projectSwitch("", trail) != nil {
		t.Error("a page outside a project has a switch")
	}
}
