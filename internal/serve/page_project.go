package serve

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/fluid-movement/prep/internal/view"
)

// projectPage is the issue list of a project; with Err set it is the
// "project unavailable" page every project page falls back to (see lookup).
type projectPage struct {
	Name, Key, Root, Err string
	// Failed is the error of the last load when the last good data is shown.
	Failed  string
	Tabs    []tab
	View, Q string
	// Tree lays the issues out as a tree and turns grouping off; otherwise
	// they are grouped by state.
	Tree         bool
	LayoutToggle tab
	Count, Shown int
	// Groups holds the rows by state; Rows holds them as a tree. One is set.
	Groups    []group
	Rows      []rowData
	FilterErr string
}

func (p projectPage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.Name, projectHref(p.Key)}}
}

func (s *Server) projectPage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	base := projectHref(e.Key)
	data := projectPage{Name: e.Name, Key: e.Key, Root: e.Root}
	if loadErr != nil {
		data.Failed = loadErr.Error()
	}
	q := r.URL.Query()
	views := view.Views(t.Project.Config)
	cur := view.DefaultView(t.Project.Config)
	for _, v := range views {
		if v.Name == q.Get("view") {
			cur = v
		}
	}
	data.View, data.Q, data.Tree = cur.Name, strings.TrimSpace(q.Get("q")), q.Get("tree") == "1"
	href := func(view string, tree bool) string {
		v := url.Values{"view": {view}}
		if data.Q != "" {
			v.Set("q", data.Q)
		}
		if tree {
			v.Set("tree", "1")
		}
		return base + "?" + v.Encode()
	}
	for _, v := range views {
		data.Tabs = append(data.Tabs, tab{Label: v.Name, Href: href(v.Name, data.Tree), Current: v.Name == cur.Name})
	}
	if data.Tree {
		data.LayoutToggle = tab{Label: "Group by state", Href: href(cur.Name, false)}
	} else {
		data.LayoutToggle = tab{Label: "Show as tree", Href: href(cur.Name, true)}
	}
	res, err := view.Rows(t, view.Query{Flags: cur.Flags, Filter: data.Q, Tree: data.Tree})
	data.Count = res.Count
	if err != nil {
		data.FilterErr = err.Error()
	}
	var rows []rowData
	for _, row := range res.Rows {
		rows = append(rows, boardRow(t, base, row.ID, row.Depth, row.Context))
	}
	data.Shown = len(rows)
	if data.Tree {
		data.Rows = rows
	} else {
		data.Groups = groupRows(rows, "")
	}
	s.render(w, http.StatusOK, "project", e.Name, data)
}
