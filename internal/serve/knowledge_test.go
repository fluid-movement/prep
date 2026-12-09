package serve

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/projects"
	"github.com/fluid-movement/prep/internal/view"
)

// Record IDs: the second is newer, so it may supersede the first.
const (
	oldDecision = "01M5AAAAAAAAAAAAAAAAAAAAAA"
	finding     = "01M5CCCCCCCCCCCCCCCCCCCCCC"
	newDecision = "01M6BBBBBBBBBBBBBBBBBBBBBB"
)

var fixedAt = time.Date(2026, 1, 3, 9, 0, 0, 0, time.UTC)

// knowledgeServer is the fixture project with three records: an old decision
// that a newer decision supersedes, and a finding. Each record cites an issue.
// It returns the server, the project root and the fixture's issue IDs.
func knowledgeServer(t *testing.T) (http.Handler, string, map[string]string) {
	t.Helper()
	root, ids := fixture(t, fixtureID)
	st := mdstore.Open(root)
	ks := &okf.Store{Root: root}
	add := func(in domain.KnowledgeRecord) {
		tr, err := domain.Load(st, ks)
		if err != nil {
			t.Fatal(err)
		}
		c, err := tr.PlanKnowledgeRecord(in)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ks.Apply(c.Knowledge); err != nil {
			t.Fatal(err)
		}
	}
	add(domain.KnowledgeRecord{ID: oldDecision, Type: "decision", Title: "Old choice", Description: "Was chosen.",
		Body: "Old body with <id> and a [new one](" + newDecision + ".md) and [beta](" + ids["beta"] + ").", Issue: ids["alpha"], At: fixedAt})
	add(domain.KnowledgeRecord{ID: finding, Type: "finding", Title: "Found thing", Description: "Was found.",
		Body: "Finding body.", Issue: ids["alpha"], At: fixedAt})
	add(domain.KnowledgeRecord{ID: newDecision, Type: "decision", Title: "New choice", Description: "Replaces the old.",
		Body: "Replaces [the old](" + oldDecision + ".md).", Issue: ids["beta"], Supersedes: []string{oldDecision}, At: fixedAt})
	_, h := newServer(t, projects.Project{Root: root, ID: fixtureID, Name: "fixture"})
	return h, root, ids
}

func entryURL(bpath string) string { return "/p/" + fixtureID + "/k" + bpath }

func TestKnowledgeListFollowsTheViewOrder(t *testing.T) {
	h, root, _ := knowledgeServer(t)
	tr, err := domain.Load(mdstore.Open(root), &okf.Store{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	paths, err := view.KnowledgePaths(tr, "--type decision,finding", false)
	if err != nil {
		t.Fatal(err)
	}
	body := get(h, "/p/"+fixtureID+"/k/").Body.String()
	last := -1
	for _, p := range paths {
		i := strings.Index(body, `href="`+entryURL(p)+`"`)
		if i < 0 || i < last {
			t.Fatalf("entry %s is missing or out of order in the list", p)
		}
		last = i
	}
	if strings.Contains(body, entryURL("/decisions/"+oldDecision+".md")+`"`) {
		t.Error("the superseded decision is listed")
	}
}

func TestEntryPageLinksIssuesAndSupersedingEntry(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	newer := get(h, entryURL("/decisions/"+newDecision+".md")).Body.String()
	for _, want := range []string{"Supersedes", `href="` + entryURL("/decisions/"+oldDecision+".md") + `"`, `href="/p/` + fixtureID + `/i/` + ids["beta"] + `"`} {
		if !strings.Contains(newer, want) {
			t.Errorf("the newer decision lacks %s", want)
		}
	}
	old := get(h, entryURL("/decisions/"+oldDecision+".md")).Body.String()
	for _, want := range []string{"Superseded by", `href="` + entryURL("/decisions/"+newDecision+".md") + `"`, `href="/p/` + fixtureID + `/i/` + ids["alpha"] + `"`} {
		if !strings.Contains(old, want) {
			t.Errorf("the old decision lacks %s", want)
		}
	}
}

func TestEntryTextRendersMarkdownAndEscapesPlaceholders(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	body := get(h, entryURL("/decisions/"+oldDecision+".md")).Body.String()
	if !strings.Contains(body, "&lt;id&gt;") {
		t.Error("a placeholder in the entry is not shown as text")
	}
	if !strings.Contains(body, `href="`+entryURL("/decisions/"+newDecision+".md")+`">new one</a>`) {
		t.Error("a bundle link in the entry text does not lead to its entry")
	}
	if !strings.Contains(body, `href="/p/`+fixtureID+`/i/`+ids["beta"]+`">beta</a>`) {
		t.Error("an issue link in the entry text does not lead to its issue")
	}
}

func TestUnknownEntryIsNotFound(t *testing.T) {
	h, _, _ := knowledgeServer(t)
	w := get(h, entryURL("/decisions/01M7ZZZZZZZZZZZZZZZZZZZZZZ.md"))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "No knowledge entry") {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestIssueDetailLinksItsKnowledgeEntries(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	body := get(h, "/p/"+fixtureID+"/i/"+ids["alpha"]).Body.String()
	for _, p := range []string{"/decisions/" + oldDecision + ".md", "/findings/" + finding + ".md"} {
		if !strings.Contains(body, `href="`+entryURL(p)+`"`) {
			t.Errorf("the issue detail does not link %s", p)
		}
	}
}
