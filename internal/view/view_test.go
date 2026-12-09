package view

import (
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
)

// fixture builds a project: a parent with two children, one of them
// in progress, and a lone open task.
func fixture(t *testing.T, cfg domain.Config) (*domain.Tree, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	st := mdstore.Open(dir)
	if _, err := st.Init("01M4AAAAAAAAAAAAAAAAAAAAAA", "test"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	var entropy io.Reader = rand.NewChaCha8([32]byte{})
	load := func() *domain.Tree {
		tr, err := domain.Load(st, &okf.Store{Root: dir})
		if err != nil {
			t.Fatal(err)
		}
		return tr
	}
	apply := func(plan func(*domain.Tree) (*domain.Change, error)) string {
		now = now.Add(time.Minute)
		c, err := plan(load())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Apply(c); err != nil {
			t.Fatal(err)
		}
		return c.IssueID
	}
	ids := map[string]string{}
	add := func(name, parent string) {
		ids[name] = apply(func(tr *domain.Tree) (*domain.Change, error) {
			return tr.PlanNew(domain.NewIssueInput{Title: name, Kind: domain.KindCode, Body: "body", Parent: parent, Entropy: entropy}, now)
		})
	}
	add("parent", "")
	add("alpha", ids["parent"])
	add("beta", ids["parent"])
	add("lone", "")
	if len(cfg.Views) > 0 {
		apply(func(tr *domain.Tree) (*domain.Change, error) { return tr.PlanConfig(cfg) })
	}
	return load(), ids
}

func rowIDs(res Result) []string {
	var out []string
	for _, r := range res.Rows {
		out = append(out, r.ID)
	}
	return out
}

func TestViewAndFilterIntersect(t *testing.T) {
	tr, ids := fixture(t, domain.Config{})
	// Both are open; the view matches parent and lone, the filter lone and
	// alpha by title. The intersection is lone alone; a union would add the
	// rest.
	res, err := Rows(tr, Query{Flags: "--text parent --text lone", Filter: "lone"})
	if err != nil {
		t.Fatal(err)
	}
	if got := rowIDs(res); !slices.Equal(got, []string{ids["lone"]}) {
		t.Fatalf("rows = %v, want only lone", got)
	}
	if res.Count != 2 {
		t.Fatalf("count = %d, want the view's 2", res.Count)
	}
	res, err = Rows(tr, Query{Flags: "--text parent", Filter: "alpha"})
	if err != nil || len(res.Rows) != 0 {
		t.Fatalf("disjoint view and filter: %v %v", rowIDs(res), err)
	}
}

func TestTreeRowsMarkContext(t *testing.T) {
	tr, ids := fixture(t, domain.Config{})
	res, err := Rows(tr, Query{Filter: "alpha", Tree: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []Row{{ids["parent"], true, 0}, {ids["alpha"], false, 1}}
	if !slices.Equal(res.Rows, want) {
		t.Fatalf("rows = %+v, want %+v", res.Rows, want)
	}
}

func TestScopeAndByState(t *testing.T) {
	tr, ids := fixture(t, domain.Config{})
	res, err := Rows(tr, Query{Scope: []string{ids["parent"]}, ByState: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := rowIDs(res); len(got) != 3 || got[0] != ids["parent"] {
		t.Fatalf("scoped rows = %v", got)
	}
	if _, err := Rows(tr, Query{Filter: "--nope"}); err == nil {
		t.Fatal("a bad filter should fail")
	}
}

func TestDefaultViewIsFirstInConfigOrder(t *testing.T) {
	cfg := domain.Config{Views: map[string]string{"Zed": "--state open", "Alpha": ""}, ViewOrder: []string{"Zed", "Alpha"}}
	if v := DefaultView(cfg); v.Name != "Zed" || v.Flags != "--state open" {
		t.Fatalf("default = %+v", v)
	}
	if v := DefaultView(domain.Config{}); v.Name != "All" || v.Flags != "" {
		t.Fatalf("no views: %+v", v)
	}
}

func TestKnowledgeOrderAndDetail(t *testing.T) {
	tr, ids := fixture(t, domain.Config{})
	paths, err := KnowledgePaths(tr, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.IsSorted(paths) {
		t.Fatalf("entries without IDs sort by path: %v", paths)
	}
	d := IssueDetail(tr, ids["parent"])
	if d == nil || d.Title != "parent" || d.Children == nil || d.Children.Total != 2 {
		t.Fatalf("detail = %+v", d)
	}
	if len(d.Sections) == 0 || d.Sections[0].Title != "Requirement" || !strings.Contains(d.Sections[0].Body, "body") {
		t.Fatalf("sections = %+v", d.Sections)
	}
	if IssueDetail(tr, "nope") != nil {
		t.Fatal("unknown issue has no detail")
	}
}
