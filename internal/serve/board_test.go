package serve

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/projects"
)

// stepFixture moves the fixture's issues through the lifecycle: alpha is
// defined, beta in progress, lone dropped; the parent stays open.
func stepFixture(t *testing.T) (root string, ids map[string]string) {
	t.Helper()
	root, ids = fixture(t, fixtureID)
	st := mdstore.Open(root)
	now := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	step := func(name string, op domain.Op, note string) {
		t.Helper()
		now = now.Add(time.Minute)
		tr, err := domain.Load(st, &okf.Store{Root: root})
		if err != nil {
			t.Fatal(err)
		}
		c, err := tr.Plan(ids[name], op, domain.Input{Actor: "tester", Now: now, Note: note, Reason: "not needed"})
		if err != nil {
			t.Fatalf("%s %s: %v", op, name, err)
		}
		if _, err := st.Apply(c); err != nil {
			t.Fatal(err)
		}
	}
	step("alpha", domain.OpDefine, "")
	step("beta", domain.OpDefine, "")
	record := func(op domain.Op, in domain.RecordInput) {
		t.Helper()
		tr, err := domain.Load(st, &okf.Store{Root: root})
		if err != nil {
			t.Fatal(err)
		}
		in.Actor, in.Now = "tester", now
		c, err := tr.PlanRecord(ids["beta"], op, in)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Apply(c); err != nil {
			t.Fatal(err)
		}
	}
	record(domain.OpContext, domain.RecordInput{Text: "Context."})
	record(domain.OpCriterion, domain.RecordInput{Acceptance: []domain.AcceptanceOp{{Op: "add", Text: "It works"}}})
	step("beta", domain.OpReady, "")
	step("beta", domain.OpClaim, "")
	step("lone", domain.OpDrop, "")
	return root, ids
}

func TestGroupRowsOrdersByLifecycleAndCollapsesResolved(t *testing.T) {
	var rows []rowData
	for _, st := range []string{"done", "open", "dropped", "in-progress", "open", "ready"} {
		rows = append(rows, rowData{State: badge{st, st}})
	}
	gs := groupRows(rows, "")
	var names []string
	for _, g := range gs {
		names = append(names, g.State)
		if want := g.State == "done" || g.State == "dropped"; g.Collapsed != want {
			t.Errorf("%s collapsed = %v", g.State, g.Collapsed)
		}
	}
	if got := strings.Join(names, " "); got != "in-progress ready open done dropped" {
		t.Errorf("groups = %s (no empty group, lifecycle order)", got)
	}
	if gs[2].Count != 2 {
		t.Errorf("open count = %d", gs[2].Count)
	}
}

func TestListIsGroupedByStateWithGlyphsShortIDsAndAge(t *testing.T) {
	root, ids := stepFixture(t)
	_, h := newServer(t, projects.Project{Root: root, ID: fixtureID, Name: "fixture"})
	body := get(h, "/p/"+fixtureID+"/").Body.String()

	// Groups in lifecycle order, each with a header; resolved ones are closed <details>.
	pos := -1
	for _, st := range []string{"in-progress", "defined", "open", "dropped"} {
		i := strings.Index(body, `data-c="group" data-state="`+st+`"`)
		if i < 0 || i < pos {
			t.Fatalf("group %s missing or out of order", st)
		}
		pos = i
	}
	if strings.Contains(body, `data-state="ready"`) || strings.Contains(body, `data-state="done"`) {
		t.Error("an empty group is rendered")
	}
	if !regexp.MustCompile(`<details class="group" id="group-dropped" data-c="group" data-state="dropped">\s*<summary class="group-head">`).MatchString(body) || strings.Contains(body, "<details class=\"group\" id=\"g-dropped\" open") {
		t.Error("the dropped group is not a closed <details>")
	}
	if !regexp.MustCompile(`<h2 class="group-head">[^\n]*<span class="group-name">Open</span><span class="group-count">1</span>`).MatchString(body) {
		t.Error("the open group header lacks its name and count")
	}

	if !strings.Contains(rowHTML(t, body, ids["parent"]), `<time data-c="time" datetime="2026-01-02T`) {
		t.Error("an issue with no records has no age from its ID")
	}

	// Each row: state glyph, short ID with the full ID in title, age.
	for name, st := range map[string]string{"alpha": "defined", "beta": "in-progress", "lone": "dropped"} {
		id := ids[name]
		row := rowHTML(t, body, id)
		if !strings.Contains(row, `data-glyph="`+st+`"`) {
			t.Errorf("%s row lacks the %s glyph: %s", name, st, row)
		}
		if !strings.Contains(row, `title="`+id+`"`) || !strings.Contains(row, `</span>`+id[len(id)-6:]+`</code>`) {
			t.Errorf("%s row lacks its short ID", name)
		}
		if !strings.Contains(row, `<time data-c="time" datetime="2026-03-04T10:`) {
			t.Errorf("%s row lacks the age of its last activity", name)
		}
		if strings.Contains(row, `data-glyph="priority-`) {
			t.Errorf("%s row shows a priority glyph for a medium issue", name)
		}
	}
	for _, id := range []string{`id="group-in-progress"`, `<symbol id="g-blocked"`, `<symbol id="g-priority-high"`} {
		if !strings.Contains(body, id) {
			t.Errorf("page lacks %s", id)
		}
	}
}

// rowHTML is the <li> of the row with the id.
func rowHTML(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, `<li class="row" id="`+id+`"`)
	if i < 0 {
		t.Fatalf("no row %s", id)
	}
	j := strings.Index(body[i:], "</li>")
	return body[i : i+j]
}

func TestPriorityGlyphOnlyWhenNotMedium(t *testing.T) {
	root, ids := fixture(t, fixtureID)
	tr, err := domain.Load(mdstore.Open(root), &okf.Store{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	for pri, want := range map[domain.Priority]string{"": "", domain.PriorityMedium: "", domain.PriorityHigh: "priority-high", domain.PriorityLow: "priority-low"} {
		tr.Issues[ids["lone"]].Priority = pri
		r := boardRow(tr, "/p/x/", ids["lone"], 0, false)
		got := ""
		if r.PriorityGlyph != nil {
			got = r.PriorityGlyph.Name
		}
		if got != want {
			t.Errorf("priority %q: glyph %q, want %q", pri, got, want)
		}
	}
}

func TestTreeModeKeepsDepthAndProgressAndGroupsOff(t *testing.T) {
	root, ids := stepFixture(t)
	_, h := newServer(t, projects.Project{Root: root, ID: fixtureID, Name: "fixture"})
	body := get(h, "/p/"+fixtureID+"/?tree=1").Body.String()
	if strings.Contains(body, `data-c="group"`) {
		t.Error("tree mode is grouped")
	}
	if !strings.Contains(rowHTML(t, body, ids["alpha"]), `data-depth="1"`) {
		t.Error("tree mode lost the depth of a child")
	}
	if !strings.Contains(rowHTML(t, body, ids["parent"]), `aria-label="Progress: 0 of 2"`) {
		t.Errorf("the parent shows no progress: %s", rowHTML(t, body, ids["parent"]))
	}
	if !strings.Contains(body, `href="/p/`+fixtureID+`/?view=`) || !strings.Contains(body, ">List") || !regexp.MustCompile(`aria-current="page">Tree`).MatchString(body) {
		t.Error("tree mode has no way back to the groups")
	}
}

func TestGalleryShowsEveryGlyphAndTheGroupHeader(t *testing.T) {
	_, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	for _, g := range []string{"open", "defined", "ready", "in-progress", "done", "dropped", "blocked", "priority-critical", "priority-high", "priority-low"} {
		if !strings.Contains(body, `<symbol id="g-`+g+`"`) || !strings.Contains(body, `data-glyph="`+g+`"`) {
			t.Errorf("the gallery lacks glyph %s", g)
		}
	}
	if n := strings.Count(body, `<h2 class="group-head">`); n < 2 {
		t.Errorf("the group header appears %d times, want both themes", n)
	}
}
