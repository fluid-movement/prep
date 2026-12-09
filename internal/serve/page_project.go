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
	Name, Root, Err string
	// Failed is the error of the last load when the last good data is shown.
	Failed       string
	Tabs         []tab
	View, Q      string
	Flat         bool
	LayoutToggle tab
	Count, Shown int
	Rows         []rowData
	FilterErr    string
}

func (projectPage) crumbs() []crumb { return []crumb{{"Projects", "/"}} }

func (s *Server) projectPage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	base := projectHref(e.Key)
	data := projectPage{Name: e.Name, Root: e.Root}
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
	data.View, data.Q, data.Flat = cur.Name, strings.TrimSpace(q.Get("q")), q.Get("flat") == "1"
	href := func(view string, flat bool) string {
		v := url.Values{"view": {view}}
		if data.Q != "" {
			v.Set("q", data.Q)
		}
		if flat {
			v.Set("flat", "1")
		}
		return base + "?" + v.Encode()
	}
	for _, v := range views {
		data.Tabs = append(data.Tabs, tab{Label: v.Name, Href: href(v.Name, data.Flat), Current: v.Name == cur.Name})
	}
	if data.Flat {
		data.LayoutToggle = tab{Label: "Show as tree", Href: href(cur.Name, false)}
	} else {
		data.LayoutToggle = tab{Label: "Show flat", Href: href(cur.Name, true)}
	}
	res, err := view.Rows(t, view.Query{Flags: cur.Flags, Filter: data.Q, Tree: !data.Flat})
	data.Count = res.Count
	if err != nil {
		data.FilterErr = err.Error()
	}
	for _, row := range res.Rows {
		data.Rows = append(data.Rows, rowFor(t, base, row.ID, row.Depth, row.Context))
	}
	data.Shown = len(data.Rows)
	s.render(w, http.StatusOK, "project", e.Name, data)
}
