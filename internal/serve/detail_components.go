package serve

import (
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"strings"
	"time"
)

// The inputs of the detail and knowledge components: the properties rail
// (c/rail), the acceptance checklist (c/checklist), the history timeline
// (c/timeline) and a knowledge entry's line (c/entry).

// railLink is a link in the rail: an issue or an entry, with its state or
// the progress of its children.
type railLink struct {
	Title, Href string
	Badge       *badge
	Progress    *progress
}

// railFact is one labelled fact of the rail. Its parts are optional; Text
// comes before At, which is a stored time shown relative by the browser.
type railFact struct {
	Label  string
	Badges []badge
	Tags   []string
	Copy   string
	Text   string
	At     *time.Time
}

// railGroup is a titled list of links in the rail.
type railGroup struct {
	Title    string
	Progress *progress
	Links    []railLink
}

// rail is the properties column beside a detail.
type rail struct {
	Facts  []railFact
	Notes  []note
	Groups []railGroup
}

// checkItem is one acceptance criterion; its text is markdown already
// rendered.
type checkItem struct {
	Text    template.HTML
	Checked bool
}

// checklist is the acceptance criteria with their progress.
type checklist struct {
	Title    string
	Progress progress
	Items    []checkItem
}

// timeEvent is one dated line of a history; its text is rendered already.
type timeEvent struct {
	At   time.Time
	Text template.HTML
}

// timeline is a history, newest first: the recent events, then the older
// ones, which are folded away.
type timeline struct {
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

// dropHeading removes a leading heading that repeats title, so a section
// or page does not show its own name twice.
func dropHeading(src, title string) string {
	s := strings.TrimLeft(src, " \t\r\n")
	line, rest, _ := strings.Cut(s, "\n")
	if !strings.HasPrefix(line, "#") {
		return src
	}
	h := strings.TrimSpace(strings.TrimRight(strings.TrimLeft(line, "#"), "# \t\r"))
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
