package serve

import (
	"strings"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

func TestDetailHasARailBesideTheContentOnWideScreens(t *testing.T) {
	h, ids := fixtureServer(t)
	body := get(h, "/p/"+fixtureID+"/i/"+ids["parent"]).Body.String()
	for _, want := range []string{
		`<div class="detail">`, `<div class="detail-grid">`, `<div class="detail-main">`,
		`<aside class="rail" data-c="rail" aria-label="Properties">`,
		`<dt>State</dt>`, `<dt>ID</dt>`, `<code class="id">` + ids["parent"] + `</code>`,
		`<h2>Children`, `href="/p/` + fixtureID + `/i/` + ids["alpha"] + `"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the issue detail lacks %q", want)
		}
	}
	if strings.Index(body, `class="detail-main"`) > strings.Index(body, `<aside class="rail"`) {
		t.Error("the rail comes before the content in the markup")
	}
	css := get(h, "/_prep/static/prep.css").Body.String()
	for _, want := range []string{"@container (inline-size >= 56rem)", "position: sticky", "minmax(0, var(--measure)) var(--rail-w)"} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet lacks the two-column detail %q", want)
		}
	}
	if strings.Contains(body, ` style="`) {
		t.Error("the detail has an inline style")
	}
}

func TestEntryDetailHasARailWithItsIssues(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	body := get(h, entryURL("/findings/"+finding+".md")).Body.String()
	for _, want := range []string{`<aside class="rail"`, `<dt>Kind</dt>`, "<dt>ID</dt>", "Referenced by", `href="/p/` + fixtureID + `/i/` + ids["alpha"] + `"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the entry lacks %q", want)
		}
	}
}

func TestAcceptanceIsAChecklistWithItsCount(t *testing.T) {
	crit := []domain.Criterion{{Text: "First with `code`", Checked: true}, {Text: "Second"}, {Text: "Third", Checked: true}}
	c := acceptance(crit, "/p/x/")
	if c.Progress.Done != 2 || c.Progress.Total != 3 {
		t.Fatalf("progress %+v, want 2 of 3", c.Progress)
	}
	if !c.Items[0].Checked || c.Items[1].Checked {
		t.Error("the checked state is not carried over")
	}
	if !strings.Contains(string(c.Items[0].Text), "<code>code</code>") {
		t.Errorf("inline code in a criterion is not code: %s", c.Items[0].Text)
	}
}

func TestHistoryIsATimelineNewestFirstWithFiveRecent(t *testing.T) {
	var src strings.Builder
	for k := range 7 {
		src.WriteString("- 2026-01-0" + string(rune('1'+k)) + "T09:00:00Z agent: event " + string(rune('a'+k)) + "\n")
	}
	tl := historyTimeline(src.String(), links{base: "/p/x/", from: "/"})
	if tl == nil {
		t.Fatal("a dated log is not a timeline")
	}
	if len(tl.Recent) != recentEvents || len(tl.Older) != 2 {
		t.Fatalf("recent %d older %d, want %d and 2", len(tl.Recent), len(tl.Older), recentEvents)
	}
	if !tl.Recent[0].At.After(tl.Recent[1].At) {
		t.Error("the newest event is not first")
	}
	if !strings.Contains(string(tl.Recent[0].Text), "event g") {
		t.Errorf("first event text %q", tl.Recent[0].Text)
	}
	if historyTimeline("plain text log without dates", links{}) != nil {
		t.Error("an undated log is shown as a timeline")
	}
}

func TestDescriptionsRenderInlineCodeOnOneLine(t *testing.T) {
	e := &domain.Entry{Path: "/decisions/x.md", Type: "decision", Title: "T", Description: "Use `/p/<key>/i/<id>` for issues.", Date: "2026-01-03"}
	k := knowEntryFor("/p/x/", e)
	if !strings.Contains(string(k.Desc), "<code>/p/&lt;key&gt;/i/&lt;id&gt;</code>") {
		t.Errorf("inline code is not rendered as code: %s", k.Desc)
	}
	if strings.Contains(string(k.Desc), "`") {
		t.Error("backticks show literally")
	}
	if k.Date == nil || !k.Date.Equal(time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("date %v", k.Date)
	}
	if k.Glyph != "◆" || k.ID != anchorID("/decisions/x.md") {
		t.Errorf("glyph %q id %q", k.Glyph, k.ID)
	}
	h, _, _ := knowledgeServer(t)
	body := get(h, "/p/"+fixtureID+"/k/").Body.String()
	if !strings.Contains(body, `<li class="entry" data-c="entry" id="k-`) {
		t.Error("the knowledge list has no entry lines")
	}
	if !strings.Contains(body, `href="/p/`+fixtureID+`/k/?type=decision"`) {
		t.Error("the knowledge list lacks the decision tab")
	}
	dec := get(h, "/p/"+fixtureID+"/k/?type=decision").Body.String()
	if strings.Contains(dec, "Found thing") || !strings.Contains(dec, "New choice") {
		t.Error("the decision tab does not narrow the list to decisions")
	}
}

func TestDropHeadingRemovesOnlyARepeatedTitle(t *testing.T) {
	if got := dropHeading("## Requirement\n\nThe text.", "Requirement"); got != "\nThe text." {
		t.Errorf("repeated heading kept: %q", got)
	}
	if got := dropHeading("## Other\n\nText.", "Requirement"); got != "## Other\n\nText." {
		t.Errorf("other heading dropped: %q", got)
	}
}

func TestInlineMarkdownUnwrapsOneParagraph(t *testing.T) {
	if got := inlineMarkdown("A `b` c.", links{}); got != "A <code>b</code> c." {
		t.Errorf("got %q", got)
	}
}
