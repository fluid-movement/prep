package serve

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The title row holds the h1, the filter and the two segmented controls;
// the old tab strip and the count line are gone.
func TestListTitleRowHoldsFilterAndSegments(t *testing.T) {
	h, _, _ := knowledgeServer(t)
	body := get(h, "/p/"+fixtureID+"/").Body.String()
	row := regexp.MustCompile(`(?s)<div class="toolbar">.*?<h1[^>]*>Issues</h1>.*?</div>\s*</header>`).FindString(body)
	if row == "" {
		t.Fatalf("no title row with the h1: %.600s", body)
	}
	if n := strings.Count(row, `class="segmented"`); n != 2 {
		t.Errorf("%d segmented controls in the title row, want 2", n)
	}
	for _, want := range []string{`data-c="filter"`, `<kbd class="filter-key"`, `type="submit" class="visually-hidden"`, `aria-current="page">List`} {
		if !strings.Contains(row, want) {
			t.Errorf("the title row lacks %s", want)
		}
	}
	for _, gone := range []string{"count-line", `class="tabs"`, " shown, ", `class="toggle"`} {
		if strings.Contains(body, gone) {
			t.Errorf("the page still has %q", gone)
		}
	}
	// A segment is a link and carries its count.
	if !regexp.MustCompile(`<a class="segment" href="[^"]*view=[^"]*"[^>]*>[^<]*<span class="segment-count">\d+</span>`).MatchString(row) {
		t.Errorf("no view segment with a count: %s", row)
	}
}

func TestProgressRing(t *testing.T) {
	for _, c := range []struct {
		p    progress
		pct  int
		done bool
	}{{progress{0, 4}, 0, false}, {progress{2, 4}, 50, false}, {progress{4, 4}, 100, true}, {progress{0, 0}, 0, false}} {
		if c.p.Pct() != c.pct || c.p.Complete() != c.done {
			t.Errorf("%+v: %d%% complete %v, want %d%% %v", c.p, c.p.Pct(), c.p.Complete(), c.pct, c.done)
		}
	}
	body := get(galleryHandler(t), "/_prep/gallery").Body.String()
	for _, want := range []string{`stroke-dasharray="0 100"`, `stroke-dasharray="50 100"`, `stroke-dasharray="100 100" transform`, `data-complete="true"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the gallery's rings lack %s", want)
		}
	}
	if strings.Contains(body, "<progress") {
		t.Error("a <progress> bar is still drawn")
	}
}

// A knowledge row shows at most two tags and counts the rest.
func TestKnowledgeEntryShowsTwoTags(t *testing.T) {
	k := knowEntry{Tags: []string{"a", "b", "c", "d"}}
	if got := strings.Join(k.ShownTags(), ","); got != "a,b" || k.MoreTags() != 2 {
		t.Errorf("shown %q, more %d", got, k.MoreTags())
	}
	if k := (knowEntry{Tags: []string{"a"}}); len(k.ShownTags()) != 1 || k.MoreTags() != 0 {
		t.Error("one tag is shown whole")
	}
	body := get(galleryHandler(t), "/_prep/gallery").Body.String()
	if !strings.Contains(body, `<span class="tag-more">+1</span>`) {
		t.Error("the gallery's entry shows no +1 for its third tag")
	}
}

// The groups' bands name the state capitalised.
func TestGroupTitlesAreCapitalised(t *testing.T) {
	gs := groupRows([]rowData{{State: badge{"in-progress", "in-progress"}}}, "")
	if len(gs) != 1 || gs[0].Title != "In progress" || gs[0].Name != "in progress" {
		t.Errorf("%+v", gs)
	}
}

func galleryHandler(t *testing.T) http.Handler {
	t.Helper()
	_, h := newServer(t)
	return h
}
