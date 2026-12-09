package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/tui/ui"
	"github.com/fluid-movement/prep/internal/view"
)

// mdLinkRe matches markdown links; the detail shows them as text plus path,
// since terminals cannot follow knowledge links and Glamour wraps URLs badly.
var mdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)

// detailMarkdown builds the detail document of an issue as markdown from
// view.IssueDetail; the detail pane renders it with ui.Markdown.
func detailMarkdown(t *domain.Tree, id string) string {
	d := view.IssueDetail(t, id)
	if d == nil {
		return ""
	}
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	p("# %s\n\n", d.Title)
	meta := []string{"**" + ui.StateLabel(d.State) + "**", string(d.Kind), "`" + id + "`"}
	if d.Priority != domain.PriorityMedium {
		meta = append(meta, "priority **"+string(d.Priority)+"**")
	}
	if d.Stale {
		meta = append(meta, "**stale**: the requirement changed since the newest baseline")
	}
	if d.Blocked {
		meta = append(meta, "blocked")
	}
	if d.Children != nil {
		meta = append(meta, fmt.Sprintf("%d/%d children resolved", d.Children.Done+d.Children.Dropped, d.Children.Total))
	}
	p("%s\n", strings.Join(meta, " · "))
	if len(d.Tags) > 0 {
		p("\n%s\n", "#"+strings.Join(d.Tags, " #"))
	}
	return b.String() + sectionsMarkdown(d)
}

// detailSections is the detail document without its title and meta line:
// requirement, open questions, context, decisions and the records after.
// The Agent screen's Issue view shows it under its own summary.
func detailSections(t *domain.Tree, id string) string {
	d := view.IssueDetail(t, id)
	if d == nil {
		return ""
	}
	return sectionsMarkdown(d)
}

func sectionsMarkdown(d *view.Detail) string {
	var b strings.Builder
	for _, s := range d.Sections {
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", s.Title, s.Body)
	}
	return mdLinkRe.ReplaceAllString(b.String(), "$1 (`$2`)")
}
