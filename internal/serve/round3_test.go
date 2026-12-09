package serve

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestProjectPageHasNoRoleStatusBesidesTheBanners(t *testing.T) {
	h, _ := fixtureServer(t)
	body := get(h, "/p/"+fixtureID+"/").Body.String()
	if n := strings.Count(body, `role="status"`); n != 2 {
		t.Errorf("%d role=status elements, want the two banners", n)
	}
}

func TestEveryPageEndsItsCrumbsWithItsOwnStepWithoutALink(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	cur := regexp.MustCompile(`<li aria-current="page">([^<]*)</li>`)
	for _, p := range []string{"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/i/" + ids["alpha"],
		"/p/" + fixtureID + "/k/", entryURL("/decisions/" + newDecision + ".md"), "/nowhere", "/p/" + fixtureID + "/i/none"} {
		body := get(h, p).Body.String()
		crumbs := body[strings.Index(body, `data-c="crumbs"`):]
		crumbs = crumbs[:strings.Index(crumbs, "</ol>")]
		if n := strings.Count(crumbs, "aria-current"); n != 1 || !cur.MatchString(crumbs) || !strings.HasSuffix(strings.TrimSpace(crumbs), "</li>") {
			t.Errorf("%s: crumbs %q", p, crumbs)
		}
		if i := strings.LastIndex(crumbs, "<li"); !strings.HasPrefix(crumbs[i:], `<li aria-current="page">`) {
			t.Errorf("%s: the last crumb is not the current page: %q", p, crumbs)
		}
	}
}

func TestNotFoundInAProjectKeepsTheCrumbsAndLinksBack(t *testing.T) {
	h, _ := fixtureServer(t)
	w := get(h, "/p/"+fixtureID+"/i/none")
	if w.Code != 404 {
		t.Fatalf("status %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `<a href="/p/`+fixtureID+`/">Back to the issues of`) || !strings.Contains(body, `<li><a href="/p/`+fixtureID+`/">`) {
		t.Errorf("not-found lacks the project crumb or link:\n%s", body)
	}
}

func TestEmptyActiveNowNamesAndLinksTheReadyIssues(t *testing.T) {
	page := buildOverview([]overviewLoad{{Name: "a", Key: "a", Root: "/a", Tree: treeOf(issueIn("r1", "First ready", "ready", day), issueIn("r2", "Second ready", "ready", day))}})
	s, _ := newServer(t)
	w := httptest.NewRecorder()
	s.render(w, 200, "overview", "prep", page)
	for _, want := range []string{`<a href="/p/a/i/r1">First ready</a>`, `<a href="/p/a/i/r2">Second ready</a>`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestResolvedIssuesShowNoPriority(t *testing.T) {
	d := issueIn("d", "Done", "done", day)
	d.Priority = "critical"
	o := issueIn("o", "Open", "open", day)
	o.Priority = "critical"
	tr := treeOf(d, o)
	if r := rowFor(tr, "/p/x/", "d", 0, false); r.Priority != nil {
		t.Error("a done issue shows its priority")
	}
	if r := rowFor(tr, "/p/x/", "o", 0, false); r.Priority == nil {
		t.Error("an open issue lost its priority")
	}
}

func TestCollapsedGroupSummaryNamesItsAction(t *testing.T) {
	s, _ := newServer(t)
	html := execComponent(t, s, "c-group", group{ID: "group-done", State: "done", Name: "done", Glyph: glyph{"done", "done"}, Count: 258, Collapsed: true})
	if !strings.Contains(html, "Show 258 done") || !strings.Contains(html, "group-chevron") {
		t.Errorf("summary: %s", html)
	}
}

func TestFlattenInlineRunsAListOnOneLine(t *testing.T) {
	got := string(flattenInline("- `a` one\n- two\n", links{base: "/p/x/"}))
	if strings.Contains(got, "<li") || strings.Contains(got, "<ul") || !strings.Contains(got, "<code>a</code>") {
		t.Errorf("got %q", got)
	}
}
