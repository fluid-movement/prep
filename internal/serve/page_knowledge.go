package serve

import (
	"net/http"

	"github.com/fluid-movement/prep/internal/view"
)

type knowledgePage struct {
	ProjectName, ProjectHref string
	Entries                  []entryRow
}

func (p knowledgePage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}}
}

// knowledgeList shows the decisions and findings, in the order the TUI's
// knowledge screen lists them, superseded ones left out as the TUI does by
// default.
func (s *Server) knowledgeList(w http.ResponseWriter, r *http.Request) {
	e, t, _, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	base := projectHref(e.Key)
	paths, err := view.KnowledgePaths(t, "--type decision,finding", false)
	if err != nil {
		s.fail(w, err)
		return
	}
	data := knowledgePage{ProjectName: e.Name, ProjectHref: base}
	for _, p := range paths {
		data.Entries = append(data.Entries, entryRowFor(base, t.Knowledge[p], ""))
	}
	s.render(w, http.StatusOK, "knowledge", e.Name+" knowledge", data)
}
