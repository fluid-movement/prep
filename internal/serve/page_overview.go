package serve

import (
	"net/http"

	"github.com/fluid-movement/prep/internal/domain"
)

type overviewPage struct{ Cards []card }

func (overviewPage) crumbs() []crumb { return nil }

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	es, err := s.entries()
	if err != nil {
		s.fail(w, err)
		return
	}
	var cards []card
	for _, e := range es {
		c := card{Key: e.Key, Name: e.Name, Root: e.Root, Href: projectHref(e.Key)}
		t, err := s.read(w, e.Root)
		if t == nil {
			if err != nil {
				c.Err = err.Error()
			}
			cards = append(cards, c)
			continue
		}
		if err != nil {
			c.Failed = err.Error()
		}
		counts := map[domain.State]int{}
		for id := range t.Issues {
			counts[t.State(id)]++
			c.Total++
		}
		for _, st := range stateNames {
			if n := counts[st]; n > 0 {
				c.Counts = append(c.Counts, badgeCount{badge{string(st), string(st)}, n})
			}
		}
		cards = append(cards, c)
	}
	s.render(w, http.StatusOK, "overview", "prep", overviewPage{Cards: cards})
}
