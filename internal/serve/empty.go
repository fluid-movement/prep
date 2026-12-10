package serve

import (
	"fmt"
	"net/url"
)

// empty is the input of the empty-state component (templates/c/empty.html):
// a title, at most one sentence and at most one action.
type empty struct {
	Title, Text string
	Action      *crumb
}

// Empty is the project list's empty state, or nil when the list shows rows or
// a filter error. With a filter it names the filter and offers to clear it.
func (p projectPage) Empty() *empty {
	if p.Shown > 0 || p.FilterErr != "" {
		return nil
	}
	if p.Q == "" {
		return &empty{Title: "No issues in this view"}
	}
	v := url.Values{"view": {p.View}}
	if p.Tree {
		v.Set("tree", "1")
	}
	return &empty{
		Title:  fmt.Sprintf("No issues match %q", p.Q),
		Action: &crumb{"Clear filter", projectHref(p.Key) + "?" + v.Encode()},
	}
}

// Empty is the not-found page's empty state: what is missing and the way
// back.
func (p notFoundPage) Empty() empty {
	return empty{Title: p.Message, Action: &p.Back}
}

// ActiveEmpty is the overview's empty "Active now".
func (p overviewPage) ActiveEmpty() empty {
	return empty{Title: "Nothing in progress", Text: fmt.Sprintf("%d ready.", p.Ready)}
}

// NoProjects is the overview's empty project table.
func (overviewPage) NoProjects() empty {
	return empty{Title: "No projects yet", Text: "Run a prep command inside a project to register it."}
}
