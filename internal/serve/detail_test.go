package serve

import (
	"regexp"
	"slices"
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
		`<p class="meta" data-c="meta">`, `<dt>ID</dt>`, `<code class="id" title="` + ids["parent"] + `"><span class="id-head">` + ids["parent"][:len(ids["parent"])-shortIDLen] + `</span>`,
		`<h2 class="rail-title">Children`, `href="/p/` + fixtureID + `/i/` + ids["alpha"] + `"`,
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
	if strings.Contains(body, "<dt>State</dt>") || strings.Contains(body, "<dt>Kind</dt>") {
		t.Error("the rail repeats the state or kind of the meta line")
	}
}

func TestEntryDetailHasARailWithItsIssues(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	body := get(h, entryURL("/findings/"+finding+".md")).Body.String()
	for _, want := range []string{`<aside class="rail"`, `data-c="meta"`, "<dt>ID</dt>", "Referenced by", `href="/p/` + fixtureID + `/i/` + ids["alpha"] + `"`} {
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
	if k.ID != anchorID("/decisions/x.md") {
		t.Errorf("id %q", k.ID)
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

func TestHistoryTimelineKeepsAllText(t *testing.T) {
	l := links{base: "/p/x/", from: "/"}
	cases := map[string]struct {
		src          string
		preamble     string
		events       int
		block        []bool // per event, newest first
		wantInEvents []string
		none         bool
	}{
		"preamble": {src: "Intro text.\n\n- 2026-01-01T09:00:00Z agent: one\n", preamble: "Intro text.", events: 1, block: []bool{false}},
		"nested list": {src: "- 2026-01-01T09:00:00Z agent: one\n  - nested a\n  - nested b\n- 2026-01-02T09:00:00Z agent: two\n",
			events: 2, block: []bool{false, true}, wantInEvents: []string{"two", "<li>nested a</li>"}},
		"undated note":       {src: "- 2026-01-01T09:00:00Z agent: one\n- note without a date\n", events: 1, block: []bool{true}, wantInEvents: []string{"note without a date"}},
		"fractional seconds": {src: "- 2026-01-01T09:00:00.123456Z agent: one\n", events: 1, block: []bool{false}},
		"no dates":           {src: "Intro only.\n- note\n", none: true},
	}
	for name, tc := range cases {
		tl := historyTimeline(tc.src, l)
		if tc.none {
			if tl != nil {
				t.Errorf("%s: an undated log is a timeline", name)
			}
			continue
		}
		if tl == nil {
			t.Errorf("%s: not a timeline", name)
			continue
		}
		all := append(slices.Clone(tl.Recent), tl.Older...)
		if len(all) != tc.events {
			t.Errorf("%s: %d events, want %d", name, len(all), tc.events)
			continue
		}
		if tc.preamble != "" && !strings.Contains(string(tl.Preamble), tc.preamble) {
			t.Errorf("%s: preamble %q lacks %q", name, tl.Preamble, tc.preamble)
		}
		if tc.preamble == "" && tl.Preamble != "" {
			t.Errorf("%s: unexpected preamble %q", name, tl.Preamble)
		}
		for i, e := range all {
			if e.Block != tc.block[i] {
				t.Errorf("%s: event %d Block=%v, want %v", name, i, e.Block, tc.block[i])
			}
			if !e.Block && (strings.Contains(string(e.Text), "<ul>") || strings.Contains(string(e.Text), "<p>")) {
				t.Errorf("%s: block markup in an inline event: %s", name, e.Text)
			}
		}
		var joined string
		for _, e := range all {
			joined += string(e.Text)
		}
		for _, w := range tc.wantInEvents {
			if !strings.Contains(joined, w) {
				t.Errorf("%s: events lack %q: %s", name, w, joined)
			}
		}
	}
	if tl := historyTimeline("- 2026-01-01T09:00:00.5Z a: x\n", l); tl == nil || tl.Recent[0].At.Nanosecond() != 500000000 {
		t.Errorf("fractional seconds lost: %+v", tl)
	}
}

func TestDropHeadingNeedsHashesAndASpace(t *testing.T) {
	for _, src := range []string{"#Requirement\n\nText.", "####### Requirement\n\nText.", "Requirement\n===\n\nText."} {
		if got := dropHeading(src, "Requirement"); got != src {
			t.Errorf("%q: dropped as a heading: %q", src, got)
		}
	}
	if got := dropHeading("###### Requirement ##\nText.", "Requirement"); got != "Text." {
		t.Errorf("h6 not dropped: %q", got)
	}
}

// metaOf is the markup of the meta line under a title.
func metaOf(t *testing.T, body string) string {
	t.Helper()
	_, rest, ok := strings.Cut(body, `<p class="meta" data-c="meta">`)
	if !ok {
		t.Fatal("no meta line")
	}
	meta, _, _ := strings.Cut(rest, "</p>")
	return meta
}

func TestMetaLineSitsUnderTheTitle(t *testing.T) {
	h, ids := fixtureServer(t)
	body := get(h, "/p/"+fixtureID+"/i/"+ids["alpha"]).Body.String()
	if strings.Index(body, "<h1") > strings.Index(body, `class="meta"`) {
		t.Error("the meta line is not under the title")
	}
	meta := metaOf(t, body)
	for _, want := range []string{`data-glyph="`, `class="prop-text"`, "<time "} {
		if !strings.Contains(meta, want) {
			t.Errorf("the meta line lacks %q: %s", want, meta)
		}
	}
	if strings.Contains(meta, "<p") || strings.Contains(meta, "<div") {
		t.Errorf("the meta line is not inline: %s", meta)
	}
}

func TestNoPillsOnADetailPage(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	for _, path := range []string{"/p/" + fixtureID + "/i/" + ids["alpha"], entryURL("/findings/" + finding + ".md")} {
		body := get(h, path).Body.String()
		if strings.Contains(body, `class="badge"`) || strings.Contains(body, `data-c="badge"`) {
			t.Errorf("%s shows a pill", path)
		}
	}
}

func TestRecordsAreOneClosedListAfterTheHistory(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	body := get(h, "/p/"+fixtureID+"/i/"+ids["alpha"]).Body.String()
	rec := strings.Index(body, `data-c="records"`)
	if rec < 0 {
		t.Fatal("the issue has no records list")
	}
	for _, h := range []string{`id="timeline-title"`, `<h2>History</h2>`, `<h2>Context</h2>`, `<h2>Requirement</h2>`} {
		if i := strings.Index(body, h); i > rec {
			t.Errorf("the records come before %s", h)
		}
	}
	if !strings.Contains(body, `Records <span class="section-count">2</span>`) {
		t.Error("the records heading lacks its count")
	}
	list := body[rec:]
	for _, want := range []string{"Old choice", "Found thing", "Old body with"} {
		if !strings.Contains(list, want) {
			t.Errorf("the records lack %q", want)
		}
	}
	if strings.Contains(body[:rec], "decision: Old choice") || strings.Contains(body[:rec], "Old body") {
		t.Error("a record is shown as a section before the records list")
	}
	re := regexp.MustCompile(`<details class="fold record" id="(k-[0-9a-f]{12})"( open)?>`)
	found := re.FindAllStringSubmatch(list, -1)
	if len(found) != 2 {
		t.Fatalf("found %d record folds, want 2", len(found))
	}
	for _, m := range found {
		if m[2] != "" {
			t.Errorf("record %s is open by default", m[1])
		}
	}
	if strings.Contains(strings.SplitN(body, `data-c="rail"`, 2)[1], "Old choice") {
		t.Error("the rail lists an inline record under Knowledge")
	}
	// An opened record stays open across a live morph: the record has an id
	// that is the same on every render, and the morph leaves the open
	// attribute of a details alone.
	again := get(h, "/p/"+fixtureID+"/i/"+ids["alpha"]).Body.String()
	if !strings.Contains(again, found[0][0]) || !strings.Contains(again, found[1][0]) {
		t.Error("the record ids change between renders")
	}
	if !strings.Contains(jsSource(t, "prep-live.js"), `!(name === "open" && node.localName === "details")`) {
		t.Error("a live morph overwrites the open state of a details")
	}
}

func TestRailCapsItsLinkLists(t *testing.T) {
	g := railGroup{ID: "rail-children"}
	for range railLinkCap + 3 {
		g.Links = append(g.Links, railLink{Title: "c", Href: "#"})
	}
	if len(g.Shown()) != railLinkCap || len(g.More()) != 3 {
		t.Errorf("a group of %d links shows %d and folds %d", len(g.Links), len(g.Shown()), len(g.More()))
	}
	if short := (railGroup{Links: g.Links[:2]}); len(short.Shown()) != 2 || short.More() != nil {
		t.Error("a short group folds links")
	}
	_, h := newServer(t)
	out := get(h, "/_prep/gallery").Body.String()
	if !strings.Contains(out, `<details class="fold rail-more" id="rail-children-light-more"><summary>Show 2 more</summary>`) {
		t.Error("the gallery's links beyond the cap are not folded")
	}
}
