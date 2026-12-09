package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
)

// Detail is everything an issue's detail screen shows.
type Detail struct {
	ID       string
	Title    string
	State    domain.State
	Kind     domain.Kind
	Priority domain.Priority // effective
	Stale    bool
	Blocked  bool
	// Children is the progress of the children; nil without children.
	Children *domain.Progress
	Tags     []string
	// Knowledge are the entries in play for the issue, in IssueEntries order.
	Knowledge []*domain.Entry
	Sections  []Section
}

// Section is a titled markdown part of a detail; empty ones are left out.
// Base is the bundle path the body is written in, for resolving its links:
// an entry's own path for a record, else "/" for the issue's text.
type Section struct {
	Title string
	Body  string
	Base  string
}

// IssueDetail builds the detail of an issue: its facts, then requirement,
// open questions, context, acceptance, records, history and resolution. It
// returns nil for an unknown issue.
func IssueDetail(t *domain.Tree, id string) *Detail {
	i := t.Issues[id]
	if i == nil {
		return nil
	}
	d := &Detail{
		ID: id, Title: i.Title, State: t.State(id), Kind: i.Kind,
		Priority: i.Priority.Effective(), Stale: t.Stale(id), Blocked: t.Blocked(id),
		Tags: i.Tags,
	}
	if len(t.Children(id)) > 0 {
		pr := t.ChildProgress(id)
		d.Children = &pr
	}
	for _, p := range t.IssueEntries(id) {
		if e := t.Knowledge[p]; e != nil {
			d.Knowledge = append(d.Knowledge, e)
		}
	}
	section := func(title, body, base string) {
		if strings.TrimSpace(body) == "" {
			return
		}
		d.Sections = append(d.Sections, Section{title, strings.TrimSpace(body), base})
	}

	section("Requirement", i.Prose, "/")
	section("Open questions", i.OpenQuestions, "/")
	section("Context", i.Context, "/")
	if len(i.Criteria) > 0 {
		var c strings.Builder
		for k, x := range i.Criteria {
			mark := " "
			if x.Checked {
				mark = "x"
			}
			fmt.Fprintf(&c, "- [%s] **%d.** %s\n", mark, k+1, x.Text)
		}
		section("Acceptance", c.String(), "/")
	}
	for _, e := range t.IssueRecords(id) {
		body := e.Description + "\n\n" + e.Body
		if e.Outcome {
			body = "**outcome**\n\n" + body
		}
		if e.Superseded {
			body = "**superseded**\n\n" + body
		}
		section(e.Type+": "+e.Title, body, e.Path)
	}
	section("History", i.History, "/")
	if r := i.Resolution; r != nil {
		var c strings.Builder
		fmt.Fprintf(&c, "**%s** by %s at %s\n", r.Outcome, r.By, r.At.UTC().Format(time.RFC3339))
		if r.Reason != "" {
			c.WriteString("\nReason: " + r.Reason + "\n")
		}
		if r.Evidence != "" {
			c.WriteString("\nEvidence: `" + r.Evidence + "`\n")
		}
		if dc := r.Documentation; dc != nil {
			for _, e := range dc.Entries {
				c.WriteString("\n- Knowledge: `" + e + "`")
			}
			if dc.NoImpact != "" {
				c.WriteString("\n- No knowledge impact: " + dc.NoImpact)
			}
			c.WriteString("\n")
		}
		if r.Note != "" {
			c.WriteString("\n" + r.Note + "\n")
		}
		section("Resolution", c.String(), "/")
	}
	return d
}
