package serve

import (
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/fluid-movement/prep/internal/domain"
)

// The inputs of the detail and knowledge components: the properties rail
// (c/rail), the acceptance checklist (c/checklist), the history timeline
// (c/timeline) and a knowledge entry's line (c/entry).

// railLink is a link in the rail: an issue or an entry, with its state
// glyph or the progress of its children. State is the issue's state ("done",
// "dropped": the title is struck), empty for an entry.
type railLink struct {
	Title, Href string
	State       string
	Glyph       *glyph
	Progress    *progress
}

// issueLink is a rail link to an issue with its state's glyph.
func issueLink(title, href string, st domain.State) railLink {
	return railLink{Title: title, Href: href, State: string(st), Glyph: &glyph{string(st), string(st)}}
}

// railFact is one labelled fact of the rail. Its parts are optional; Text
// comes before At, which is a stored time shown relative by the browser.
type railFact struct {
	Label string
	Tags  []string
	Copy  string
	Text  string
	At    *time.Time
}

// railLinkCap is how many links of a group show before the rest fold away.
const railLinkCap = 8

// railGroup is a titled list of links in the rail. ID keeps the fold of the
// links beyond the cap stable across a live update.
type railGroup struct {
	ID       string
	Title    string
	Progress *progress
	Links    []railLink
}

// Shown is the links before the cap; More is the rest, folded.
func (g railGroup) Shown() []railLink { return g.Links[:min(len(g.Links), railLinkCap)] }
func (g railGroup) More() []railLink {
	if len(g.Links) <= railLinkCap {
		return nil
	}
	return g.Links[railLinkCap:]
}

// rail is the properties column beside a detail: one panel of labelled
// facts, notes and link lists.
type rail struct {
	Facts  []railFact
	Notes  []note
	Groups []railGroup
}

// metaLine is the one line under a detail's title: properties (state, kind,
// priority), tags and the age, separated by dots.
type metaLine struct {
	Props []badge
	Tags  []string
	// More counts the tags left out of Tags.
	More int
	Age  *time.Time
}

// Glyph is the icon of a property: a state or a priority; none for a kind.
func (b badge) Glyph() *glyph {
	if b.Tone == "kind" {
		return nil
	}
	return &glyph{b.Tone, b.Text}
}

// record is one decision or finding of an issue, shown folded in the
// records list: its kind, title and rendered text.
type record struct {
	ID, Kind, Title string
	Body            template.HTML
}

// records is the list of an issue's records, all closed by default.
type records struct {
	// IDSuffix keeps the heading id unique where a page shows two.
	IDSuffix string
	Items    []record
}

// checkItem is one acceptance criterion; its text is markdown already
// rendered.
type checkItem struct {
	Text    template.HTML
	Checked bool
}

// checklist is the acceptance criteria with their progress.
type checklist struct {
	// IDSuffix keeps the heading id unique where a page shows two.
	IDSuffix string
	Title    string
	Progress progress
	Items    []checkItem
}

// timeEvent is one dated line of a history; its text is rendered already.
type timeEvent struct {
	At   time.Time
	Text template.HTML
	// Block is an event of more than one line: its Text is block markdown
	// (paragraphs, lists) and goes in a div, not a span.
	Block bool
}

// timeline is a history, newest first: the recent events, then the older
// ones, which are folded away.
type timeline struct {
	// IDSuffix keeps the heading id unique where a page shows two.
	IDSuffix string
	// Preamble is the text before the first dated event, rendered.
	Preamble      template.HTML
	Recent, Older []timeEvent
}

// knowEntry is a knowledge entry as one line of a list: its glyph, title,
// label, tags and age, with its description on a second line.
type knowEntry struct {
	ID, Href, Title string
	// Label is a relation's label ("Supersedes"); empty in lists.
	Label string
	Kind  badge
	Glyph string
	Desc  template.HTML
	Tags  []string
	Note  *note
	// Date is the entry's date; nil when it has none.
	Date *time.Time
}

// inlineMarkdown renders a short markdown text without its paragraph, so
// inline code, emphasis and links show inside a line.
func inlineMarkdown(src string, l links) template.HTML {
	h := strings.TrimSpace(string(markdown(src, l)))
	if inner, ok := strings.CutPrefix(h, "<p>"); ok && strings.Count(h, "<p>") == 1 {
		if inner, ok = strings.CutSuffix(inner, "</p>"); ok {
			return template.HTML(inner)
		}
	}
	return template.HTML(h)
}

// flattenInline renders a short markdown text as inline text for a list
// line: block elements (paragraphs, lists, headings) are dropped and their
// text runs on, separated by a space, so a description written as a list
// reads as one line.
func flattenInline(src string, l links) template.HTML {
	z := html.NewTokenizer(strings.NewReader(string(markdown(src, l))))
	var b strings.Builder
	space := func() {
		if s := b.String(); s != "" && !strings.HasSuffix(s, " ") {
			b.WriteByte(' ')
		}
	}
	for {
		switch z.Next() {
		case html.ErrorToken:
			return template.HTML(strings.TrimSpace(b.String()))
		case html.TextToken, html.SelfClosingTagToken:
			b.Write(z.Raw())
		case html.StartTagToken, html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "a", "code", "em", "strong", "del":
				b.Write(z.Raw())
			default:
				space()
			}
		}
	}
}

// dropHeading removes a leading heading that repeats title, so a section
// or page does not show its own name twice.
func dropHeading(src, title string) string {
	s := strings.TrimLeft(src, " \t\r\n")
	line, rest, _ := strings.Cut(s, "\n")
	hashes := len(line) - len(strings.TrimLeft(line, "#"))
	if hashes < 1 || hashes > 6 || !strings.HasPrefix(line[hashes:], " ") {
		return src
	}
	h := strings.TrimSpace(strings.TrimRight(line[hashes:], "# \t\r"))
	if !strings.EqualFold(h, strings.TrimSpace(title)) {
		return src
	}
	return rest
}

// anchorID is the stable element ID of a knowledge entry, from its bundle
// path, so a morph keeps the same row for the same entry.
func anchorID(bpath string) string {
	sum := sha256.Sum256([]byte(bpath))
	return "k-" + hex.EncodeToString(sum[:6])
}

// kindGlyph is the one-character mark of an entry's kind.
func kindGlyph(kind string) string {
	switch kind {
	case "decision":
		return "◆"
	case "finding":
		return "◇"
	}
	return "•"
}

// entryDate reads an entry's date, a day or a full timestamp.
func entryDate(s string) *time.Time {
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}
