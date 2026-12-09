package view

import (
	"cmp"
	"slices"
	"strings"

	"github.com/fluid-movement/prep/internal/domain"
)

// KnowledgePaths lists the entries a filter matches, in display order. The
// filter is the knowledge screen's flag text; superseded entries are left
// out unless showSuperseded.
func KnowledgePaths(t *domain.Tree, filter string, showSuperseded bool) ([]string, error) {
	f, err := domain.ParseKnowledgeFilter(strings.Fields(filter))
	if err != nil {
		return nil, err
	}
	paths := t.QueryKnowledge(f)
	paths = slices.DeleteFunc(paths, func(p string) bool {
		return t.Knowledge[p].Superseded && !showSuperseded
	})
	SortKnowledge(t, paths)
	return paths, nil
}

// SortKnowledge orders entry paths: records (entries with an ID) first,
// newest first by date then ID, then the other entries by path.
func SortKnowledge(t *domain.Tree, paths []string) {
	slices.SortStableFunc(paths, func(a, b string) int {
		x, y := t.Knowledge[a], t.Knowledge[b]
		if (x.ID != "") != (y.ID != "") {
			if x.ID != "" {
				return -1
			}
			return 1
		}
		if x.ID != "" {
			if c := cmp.Compare(y.Date, x.Date); c != 0 {
				return c
			}
			return cmp.Compare(y.ID, x.ID)
		}
		return cmp.Compare(a, b)
	})
}

// Relation is a link from an entry to another entry.
type Relation struct {
	Label string
	Path  string
}

// EntryIssues are the issues an entry links to: a record's own issue, else
// the issues that reference the entry.
func EntryIssues(t *domain.Tree, e *domain.Entry) []string {
	if e.ID != "" {
		return []string{e.Issue}
	}
	return t.EntryIssues(e.Path)
}

// RecordLinks resolves both directions of the supersession relationship.
func RecordLinks(t *domain.Tree, e *domain.Entry) []Relation {
	var out []Relation
	for _, id := range e.Supersedes {
		if r, err := t.ResolveRecord(id); err == nil {
			out = append(out, Relation{"Supersedes", r.Path})
		}
	}
	var newer []string
	for p, r := range t.Knowledge {
		if e.ID != "" && slices.Contains(r.Supersedes, e.ID) {
			newer = append(newer, p)
		}
	}
	slices.Sort(newer)
	for _, p := range newer {
		out = append(out, Relation{"Superseded by", p})
	}
	return out
}
