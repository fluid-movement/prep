package serve

import (
	"net/http"

	"github.com/fluid-movement/prep/internal/view"
)

type knowledgePage struct {
	ProjectName, ProjectHref string
	Failed                   string
	Tabs                     []tab
	Entries                  []knowEntry
}

func (p knowledgePage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}, {"Knowledge", ""}}
}

// knowledgeList shows the decisions and findings, in the order the TUI's
// knowledge screen lists them, superseded ones left out as the TUI does by
// default. The tabs narrow it to one kind with ?type=decision or finding.
func (s *Server) knowledgeList(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	base := projectHref(e.Key)
	kind := r.URL.Query().Get("type")
	filter := "--type decision,finding"
	if kind == "decision" || kind == "finding" {
		filter = "--type " + kind
	} else {
		kind = ""
	}
	paths, err := view.KnowledgePaths(t, filter, false)
	if err != nil {
		s.fail(w, err)
		return
	}
	data := knowledgePage{ProjectName: e.Name, ProjectHref: base, Tabs: []tab{
		{"All", base + "k/", kind == ""},
		{"Decisions", base + "k/?type=decision", kind == "decision"},
		{"Findings", base + "k/?type=finding", kind == "finding"},
	}}
	if loadErr != nil {
		data.Failed = loadErr.Error()
	}
	for _, p := range paths {
		data.Entries = append(data.Entries, knowEntryFor(base, t.Knowledge[p]))
	}
	s.render(w, http.StatusOK, "knowledge", e.Name+" knowledge", data)
}
