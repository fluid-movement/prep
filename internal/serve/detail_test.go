package serve

import (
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
