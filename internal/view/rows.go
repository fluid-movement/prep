// Package view computes what prep's screens show from a loaded domain tree
// and knowledge bundle: issue rows with their context rows, saved views
// combined with filters, the default view, knowledge order, links between
// knowledge entries and issues, and an issue's detail. It follows the TUI's
// semantics and is the one place they are defined, so the TUI and the web UI
// cannot drift. It is pure: no storage, no clock, no terminal.
package view

import (
	"slices"
	"strings"

	"github.com/fluid-movement/prep/internal/domain"
)

// Row is one issue row of a list.
type Row struct {
	ID string
	// Context marks a row shown only for the tree around the matches: an
	// ancestor or the focused parent that the query did not match itself.
	Context bool
	// Depth is the row's nesting among the rows shown; 0 when flat.
	Depth int
}

// Query selects and lays out issue rows.
type Query struct {
	// Flags is the saved view's query, prep list flags.
	Flags string
	// Filter is the filter bar text, intersected with the view.
	Filter string
	// Match is an already parsed filter, used instead of Filter when set
	// (the CLI parses its arguments itself, so values may hold spaces).
	Match *domain.Filter
	// Scope is a path of focused parents; the last is the root the rows
	// are narrowed to (itself and its descendants).
	Scope []string
	// Tree lays the rows out as a tree with context ancestors, else flat.
	Tree bool
	// ByState orders the scope root's children by state, open first.
	ByState bool
	// Folded hides the descendants of these issues in a tree.
	Folded map[string]bool
}

// Result is the rows of a query and how many issues the view alone matched
// (before the filter and the scope).
type Result struct {
	Rows  []Row
	Count int
}

// Rows runs the query. On a filter error Count is still the view's count.
func Rows(t *domain.Tree, q Query) (Result, error) {
	var res Result
	f, err := domain.ParseFilter(strings.Fields(q.Flags))
	var ids []string
	if err == nil {
		ids, err = t.Query(f)
	}
	if err != nil {
		return res, err
	}
	res.Count = len(ids)
	if q.Filter != "" || q.Match != nil {
		var ff domain.Filter
		var err error
		if q.Match != nil {
			ff = *q.Match
		} else {
			ff, err = ParseFilterText(q.Filter)
		}
		var keep []string
		if err == nil {
			keep, err = t.Query(ff)
		}
		if err != nil {
			return res, err
		}
		// The view and the filter combine as an intersection.
		in := map[string]bool{}
		for _, id := range keep {
			in[id] = true
		}
		var kept []string
		for _, id := range ids {
			if in[id] {
				kept = append(kept, id)
			}
		}
		ids = kept
	}

	root := ""
	inScope := map[string]bool{}
	if len(q.Scope) > 0 {
		root = q.Scope[len(q.Scope)-1]
		inScope[root] = true
		for _, d := range t.Descendants(root) {
			inScope[d] = true
		}
		var kept []string
		for _, id := range ids {
			if inScope[id] {
				kept = append(kept, id)
			}
		}
		ids = kept
	}
	matched := map[string]bool{}
	for _, id := range ids {
		matched[id] = true
	}

	var list []string
	if q.Tree {
		all := t.WithAncestors(ids)
		if root != "" {
			all = append(all, root)
			var kept []string
			for _, id := range all {
				if inScope[id] {
					kept = append(kept, id)
				}
			}
			all = kept
		}
		list = t.TreeOrder(all)
	} else {
		if root != "" && !matched[root] {
			list = append(list, root)
		}
		list = append(list, ids...)
	}
	if q.ByState && root != "" {
		if !q.Tree {
			// Flat: the root first, then everything below by state.
			rest := slices.DeleteFunc(slices.Clone(list), func(id string) bool { return id == root })
			slices.SortStableFunc(rest, func(a, b string) int { return StateRank(t.State(a)) - StateRank(t.State(b)) })
			list = append([]string{root}, rest...)
		} else {
			list = byState(t, root, list)
		}
	}
	if q.Tree && len(q.Folded) > 0 {
		var visible []string
		for _, id := range list {
			hidden := false
			for _, a := range t.Ancestors(id) {
				if q.Folded[a] {
					hidden = true
					break
				}
			}
			if !hidden {
				visible = append(visible, id)
			}
		}
		list = visible
	}

	inList := map[string]bool{}
	for _, id := range list {
		inList[id] = true
	}
	for _, id := range list {
		depth := 0
		if q.Tree {
			for _, a := range t.Ancestors(id) {
				if inList[a] {
					depth++
				}
			}
		}
		res.Rows = append(res.Rows, Row{ID: id, Context: !matched[id], Depth: depth})
	}
	return res, nil
}

// StateRank orders issues by lifecycle state for the children view: open
// first, resolved last.
func StateRank(s domain.State) int {
	return slices.Index([]domain.State{domain.StateOpen, domain.StateDefined, domain.StateReady, domain.StateInProgress, domain.StateDone, domain.StateDropped}, s)
}

// byState reorders a laid-out list whose first entry is root: the root
// stays first, and each direct child moves with its subtree, ordered by
// the child's state (stable, so priority order holds within a state).
func byState(t *domain.Tree, root string, list []string) []string {
	if len(list) == 0 || list[0] != root {
		return list
	}
	var chunks [][]string
	for _, id := range list[1:] {
		if t.Issues[id].Parent == root || len(chunks) == 0 {
			chunks = append(chunks, nil)
		}
		chunks[len(chunks)-1] = append(chunks[len(chunks)-1], id)
	}
	slices.SortStableFunc(chunks, func(a, b []string) int { return StateRank(t.State(a[0])) - StateRank(t.State(b[0])) })
	out := []string{root}
	for _, c := range chunks {
		out = append(out, c...)
	}
	return out
}

// ParseFilterText reads filter bar input: prep list flags, with bare words
// joined into one --text phrase (repeated --text flags would OR). A word
// starting with - is a flag (perhaps half typed), never a title search.
func ParseFilterText(s string) (domain.Filter, error) {
	var args, words []string
	fields := strings.Fields(s)
	for k := 0; k < len(fields); k++ {
		f := fields[k]
		if !strings.HasPrefix(f, "-") {
			words = append(words, f)
			continue
		}
		args = append(args, f)
		name := strings.TrimPrefix(f, "--")
		kind := domain.FlagKind(name)
		takesValue := !strings.Contains(name, "=") && (kind == domain.FlagList || kind == domain.FlagText)
		if takesValue && k+1 < len(fields) {
			k++
			args = append(args, fields[k])
		}
	}
	if len(words) > 0 {
		args = append(args, "--text", strings.Join(words, " "))
	}
	return domain.ParseFilter(args)
}

// View is a saved view: a name and its query flags.
type View struct {
	Name  string
	Flags string
}

// Views lists the saved views in config order; a project without any has
// one view, All, without flags.
func Views(c domain.Config) []View {
	var out []View
	for _, n := range domain.ViewNames(c) {
		out = append(out, View{Name: n, Flags: c.Views[n]})
	}
	if len(out) == 0 {
		out = []View{{Name: "All"}}
	}
	return out
}

// DefaultView is the view shown first: the first saved view in config order.
func DefaultView(c domain.Config) View { return Views(c)[0] }
