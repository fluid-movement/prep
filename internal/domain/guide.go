package domain

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

// Candidate is a knowledge entry suggested for an issue, listed by title and
// description only; the agent opens what it needs.
type Candidate struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Via         string `json:"via"`
}

// Candidates resolves knowledge context for an issue. Entry points, in order:
// links from the issue's context, the parent chain's links, entries whose
// scope overlaps the files the issue touches, and the overview entry.
func (t *Tree) Candidates(id string, touched []string) []Candidate {
	var out []Candidate
	seen := map[string]bool{}
	addEntry := func(p, via string) {
		e := t.Knowledge[p]
		if e == nil || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, Candidate{Path: p, Title: e.Title, Description: e.Description, Via: via})
	}
	i := t.Issues[id]
	for _, l := range i.ContextLinks {
		addEntry(l, "context")
	}
	for _, a := range t.Ancestors(id) {
		if ai := t.Issues[a]; ai != nil {
			for _, l := range ai.ContextLinks {
				addEntry(l, "parent:"+a)
			}
		}
	}
	files := append(append([]string(nil), i.ContextPaths...), touched...)
	for _, p := range sortedKeys(t.Knowledge) {
		e := t.Knowledge[p]
		for _, s := range e.Scope {
			if overlaps(s, files) {
				addEntry(p, "scope:"+s)
				break
			}
		}
	}
	addEntry(OverviewEntry, "overview")
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func overlaps(scope string, files []string) bool {
	for _, f := range files {
		if ScopeMatch(scope, f) || ScopeMatch(f, scope) {
			return true
		}
	}
	return false
}

// ScopeMatch reports whether a path matches a scope pattern. Patterns support
// *, ? and **; a plain directory matches everything below it.
func ScopeMatch(pattern, p string) bool {
	pattern = strings.TrimPrefix(strings.TrimSpace(pattern), "./")
	p = strings.TrimPrefix(strings.TrimSpace(p), "./")
	if pattern == "" || p == "" {
		return false
	}
	if !strings.ContainsAny(pattern, "*?[") {
		dir := strings.TrimSuffix(pattern, "/")
		return p == dir || strings.HasPrefix(p, dir+"/")
	}
	return globRegexp(pattern).MatchString(p)
}

var globCache = map[string]*regexp.Regexp{}

func globRegexp(pattern string) *regexp.Regexp {
	if re, ok := globCache[pattern]; ok {
		return re
	}
	var b strings.Builder
	b.WriteString("^")
	for k := 0; k < len(pattern); k++ {
		c := pattern[k]
		switch {
		case c == '*' && k+1 < len(pattern) && pattern[k+1] == '*':
			k++
			if k+1 < len(pattern) && pattern[k+1] == '/' {
				k++
				b.WriteString("(?:.*/)?")
			} else {
				b.WriteString(".*")
			}
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("(?:/.*)?$")
	re := regexp.MustCompile(b.String())
	globCache[pattern] = re
	return re
}

// Pointer is an input the agent may read, by path.
type Pointer struct {
	Path    string `json:"path"`
	What    string `json:"what"`
	Command string `json:"command,omitempty"` // the write command for this record
}

// Record names a decision record linked to an issue.
type Record struct {
	ID    string `json:"id"`
	Path  string `json:"path"`
	Title string `json:"title"`
	From  string `json:"from,omitempty"` // ancestor issue, empty for the issue itself
}

// Guide is the step contract for an issue: where it is, what can happen
// next, what blocks it, what to read and where outputs go.
type Guide struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Kind         Kind         `json:"kind"`
	State        State        `json:"state"`
	Stale        bool         `json:"stale"`
	Parent       bool         `json:"parent"`
	Actionable   bool         `json:"actionable"`
	Step         string       `json:"step"`
	Instructions []string     `json:"instructions"`
	Transitions  []Transition `json:"transitions"`
	Inputs       []Pointer    `json:"inputs"`
	Knowledge    []Candidate  `json:"knowledge"`
	Outputs      []Pointer    `json:"outputs"`
	Requirement  string       `json:"requirement,omitempty"`
	Criteria     []Criterion  `json:"criteria,omitempty"`
	Context      string       `json:"context,omitempty"`
	Decisions    []Record     `json:"decisions,omitempty"`
	DoD          []string     `json:"definition_of_done,omitempty"`
	Diagnostics  []Diagnostic `json:"diagnostics,omitempty"`
	Alerts       []string     `json:"alerts,omitempty"` // project-wide alerts
}

// BuildGuide assembles the step contract. issueDir maps an ID to its
// directory path for pointers; touched lists files the issue touches.
func (t *Tree) BuildGuide(id string, issueDir func(string) string, touched []string) Guide {
	i := t.Issues[id]
	s := t.State(id)
	stale := t.Stale(id)
	parent := t.IsParent(id)
	g := Guide{ID: id, Title: i.Title, Kind: i.Kind, State: s, Stale: stale, Parent: parent, Actionable: t.Actionable(id)}
	dir := issueDir(id)
	f := func(name string) string { return path.Join(dir, name) }

	for _, op := range Ops {
		if !t.Applicable(id, op) {
			continue
		}
		unmet, needs := t.Gates(id, op, nil)
		cmd := "prep " + string(op) + " " + id
		for _, n := range needs {
			cmd += " " + n
		}
		g.Transitions = append(g.Transitions, Transition{Op: op, Command: cmd, Allowed: len(unmet) == 0, Unmet: unmet, Needs: needs})
	}

	// An implementer's brief carries the issue's own records as content, so
	// they are not also listed as files to read.
	brief := !stale && !parent && i.Kind == KindCode && (s == StateInProgress || (s == StateReady && len(t.UnresolvedDeps(id)) == 0))
	g.Requirement, g.Criteria, g.Context = i.Body, i.Criteria, i.Context
	for _, d := range t.LinkedDecisions(id) {
		e := d.Entry
		g.Decisions = append(g.Decisions, Record{ID: e.ID, Path: e.Path, Title: e.Title, From: d.From})
	}
	if brief {
		g.DoD = append([]string(nil), t.Project.DoD...)
	}

	// Inputs: the issue's own records first, then upstream outputs.
	if strings.TrimSpace(g.Requirement) == "" {
		g.Inputs = append(g.Inputs, Pointer{f("issue.md"), "requirement and open questions", ""})
	}
	if s != StateOpen && !brief {
		for _, p := range []Pointer{{f("acceptance.md"), "acceptance criteria", ""}, {f("context.md"), "implementation context", ""}, {".prep/knowledge/decisions/", "decision records", ""}} {
			if !i.HasFile(path.Base(p.Path)) {
				continue
			}
			if (path.Base(p.Path) == "acceptance.md" && len(g.Criteria) > 0) || (path.Base(p.Path) == "context.md" && strings.TrimSpace(g.Context) != "") {
				continue
			}
			g.Inputs = append(g.Inputs, p)
		}
		if i.HasFile("history.md") && (s == StateInProgress || s.Terminal()) {
			g.Inputs = append(g.Inputs, Pointer{f("history.md"), "work log", ""})
		}
	}
	for _, a := range t.Ancestors(id) {
		if ai := t.Issues[a]; ai != nil && strings.TrimSpace(ai.Context) != "" {
			g.Inputs = append(g.Inputs, Pointer{path.Join(issueDir(a), "context.md"), "parent context: " + ai.Title, ""})
		}
	}
	for _, d := range i.DependsOn {
		di := t.Issues[d]
		if di == nil {
			continue
		}

		for _, e := range t.IssueRecords(d) {
			g.Inputs = append(g.Inputs, Pointer{".prep/knowledge" + e.Path, e.Title, "prep knowledge show " + e.Path})
		}
	}
	g.Knowledge = t.Candidates(id, touched)
	for _, d := range Validate(t) {
		if d.Issue == id {
			g.Diagnostics = append(g.Diagnostics, d)
		}
	}
	g.Step, g.Instructions, g.Outputs = stepContract(t, i, s, stale, parent, f)
	if brief {
		g.Outputs = []Pointer{{f("history.md"), "work log", "prep log " + id + " <text>"}}
	}
	if brief && s == StateInProgress && readyForCheck(i.History) {
		g.Step, g.Instructions = "check", checkerBrief(id)
	}
	return g
}

func stepContract(t *Tree, i *Issue, s State, stale, parent bool, f func(string) string) (string, []string, []Pointer) {
	if stale {
		return "resolve-drift", []string{
			"The requirement or kind changed since the newest baseline (" + i.LatestBaseline().Name + "). Compare issue.md with " + f("baselines/"+i.LatestBaseline().Name+".md") + ".",
			"Trivial change (typo, rewording): run prep define " + i.ID + " --trivial. A new baseline is written; enrichment stays valid.",
			"Real change: run prep define " + i.ID + ", then re-enrich: update the context (prep context) and criteria (prep criterion), and record new decisions with prep decide --supersedes <id> for the ones they replace. Never delete decisions. Finish with prep ready " + i.ID + ".",
			"An issue in progress must be released (prep release) before it can be re-defined.",
		}, []Pointer{{f("baselines/"), "new baseline, written by prep define", ""}}
	}
	switch s {
	case StateOpen:
		return "define", []string{
			"Settle what and why with the user; the user has authority over the requirement.",
			"Write the requirement as prose with prep edit " + i.ID + " --body-file - (stdin). List anything unresolved under '## Open questions'.",
			"Checking code is fine when it tests whether a requirement makes sense; do not plan the implementation yet.",
			"When the Open questions section is empty, run prep define " + i.ID + " to write the baseline.",
		}, []Pointer{{f("issue.md"), "requirement prose, empty Open questions section", "prep edit " + i.ID + " --body-file -"}}
	case StateDefined:
		if t.completeFromDefined(i.ID) {
			result := "Record the agreed outcome with prep decide " + i.ID + " --title <title> --description <description> --body-file - --outcome."
			output := Pointer{".prep/knowledge/decisions/", "decision outcome", "prep decide " + i.ID + " --title <title> --description <description> --body-file - --outcome"}
			if i.Kind == KindResearch {
				result = "Record the answer with prep finding " + i.ID + " --title <title> --description <description> --body-file -."
				output = Pointer{".prep/knowledge/findings/", "research findings", "prep finding " + i.ID + " --title <title> --description <description> --body-file -"}
			}
			return "complete", []string{
				result,
				"Check any existing acceptance criteria and resolve requirement drift.",
				"Then run prep complete " + i.ID + ". Ready and claim are optional when handing the issue off: prep ready " + i.ID + ", then prep claim " + i.ID + ".",
			}, []Pointer{output, {f("resolution.md"), "written by prep complete", ""}}
		}
		ins := []string{
			"Enrich: settle how. The agent drafts, the user agrees.",
			"Context: implementation context derived from the requirement, with prep context " + i.ID + " --body-file -. Link relevant knowledge entries with bundle-relative links such as [Export](/components/export.md); mention code paths in backticks.",
			"Decisions: prep decide " + i.ID + " --title <title> --description <description> --body-file - appends a dated entry with rationale and alternatives considered; --supersedes <record-id> replaces an earlier one.",
			"Acceptance: prep criterion " + i.ID + " --add <text> (repeatable) for checkable criteria.",
		}
		switch {
		case parent:
			ins = append(ins, "This is a parent: it completes when all children are resolved and its own criteria are checked. Context is optional.")
		case i.Kind == KindResearch:
			ins = append(ins, "Research: context.md states the question, the scope, and what counts as answered.")
		case i.Kind == KindDecision:
			ins = append(ins, "Decision: context.md states the question and the options.")
		case i.Kind == KindManual:
			ins = append(ins, "Manual: enrichment is optional; acceptance criteria are required.")
		case i.Kind == KindCode:
			ins = append(ins, "Code: context from the codebase is required.")
		}
		ins = append(ins, "Then run prep ready "+i.ID+" to sign off against the current baseline.")
		return "enrich", ins, []Pointer{
			{f("context.md"), "implementation context", "prep context " + i.ID + " --body-file -"},
			{".prep/knowledge/decisions/", "decision records", "prep decide " + i.ID + " --title <title> --description <description> --body-file -"},
			{f("acceptance.md"), "acceptance criteria", "prep criterion " + i.ID + " --add <text>"},
		}
	case StateReady:
		if parent {
			return "complete-parent", []string{
				"Work happens in the children; use prep next --under " + i.ID + ".",
				"When all children are done or dropped and the criteria in acceptance.md are checked, run prep complete " + i.ID + ".",
			}, []Pointer{{f("acceptance.md"), "check criteria", "prep criterion " + i.ID + " --check <n>"}}
		}
		if deps := t.UnresolvedDeps(i.ID); len(deps) > 0 {
			return "wait", []string{"Blocked by unresolved dependencies: " + strings.Join(deps, ", ") + "."}, nil
		}
		ins := []string{"Claim the issue before implementing: prep claim " + i.ID + "."}
		if i.Kind == KindCode {
			ins = append(ins, implementerRole(i.ID)...)
		}
		return "claim", ins, []Pointer{{f("claim.md"), "written by prep claim", ""}}
	case StateInProgress:
		ins := []string{
			"Implement against the context and acceptance criteria. Log notable steps with prep log " + i.ID + " <text>.",
			"Check criteria as they are met with prep criterion " + i.ID + " --check <n> (numbers as prep show lists them). Writes during implementation are reviewed as a batch at completion.",
			"Record decisions and findings with prep decide or prep finding; records are immutable.",
		}
		if i.Kind == KindCode && !parent {
			ins = implementerRole(i.ID)
		}
		var outs []Pointer
		switch {
		case parent:
		case i.Kind == KindCode:
		case i.Kind == KindResearch:
			ins = append(ins, "Write the answer with prep finding "+i.ID+" --body-file -, then run prep complete "+i.ID+".")
			outs = append(outs, Pointer{".prep/knowledge/findings/", "research findings", "prep finding " + i.ID + " --title <title> --description <description> --body-file -"})
		case i.Kind == KindDecision:
			ins = append(ins, "After agreement, record the decision with prep decide "+i.ID+" --title <title> --description <description> --body-file - --outcome, then run prep complete "+i.ID+".")
		case i.Kind == KindManual:
			ins = append(ins, "Manual issues are completed by the user, usually in the TUI; with the CLI: prep complete "+i.ID+".")
		}
		ins = append(ins, "Stopping without finishing: prep release "+i.ID+" --reason <why>.")
		outs = append(outs, Pointer{f("history.md"), "work log", "prep log " + i.ID + " <text>"}, Pointer{f("acceptance.md"), "checked criteria", "prep criterion " + i.ID + " --check <n>"}, Pointer{".prep/knowledge/", "knowledge entries changed by this issue", "prep finding " + i.ID + " --title <title> --description <description> --body-file -"}, Pointer{f("resolution.md"), "written by prep complete", ""})
		if CheckedAll(i.Criteria) {
			return "check", ins, outs
		}
		return "implement", ins, outs
	case StateDone, StateDropped:
		return "resolved", []string{"The issue is resolved; its records are history. Create a new issue for further change."}, nil
	}
	return "", nil, nil
}

// readyForCheck reports whether the latest work-log line says the
// implementer stopped for a check.
// readyForCheck reports whether the latest role marker in the work log is
// the implementer's 'ready for check'. A checker's 'Check failed' sends the
// issue back; any other line (a note, a probe) leaves the state as it was.
func readyForCheck(history string) bool {
	lines := strings.Split(strings.TrimSpace(history), "\n")
	for k := len(lines) - 1; k >= 0; k-- {
		l := strings.ToLower(lines[k])
		switch {
		case strings.Contains(l, "check failed"):
			return false
		case strings.Contains(l, "ready for check"):
			return true
		}
	}
	return false
}

// implementerRole is the instruction set for an agent implementing a code
// issue. Implementer and checker are passes: with another agent checking it
// logs ready for check and stops; alone it checks separately and completes.
func implementerRole(id string) []string {
	return []string{
		"Implement exactly the requirement and context, nothing beyond. Run the checks the context lists.",
		"Record decisions made while implementing with prep decide " + id + " --title <T> --description <one line> --body <why>.",
		"When the checks pass and another agent will check, run prep log " + id + " 'Implemented, ready for check: <one sentence>' and stop. Working alone, check in a separate pass against the criteria and the Definition of Done (prep criterion " + id + " --check <n>), then run prep complete " + id + " [--commit <hash>].",
		"Never run git commit or git push, and never run live evals (prep eval run).",
		"If the context conflicts with the code or tests, log the conflict with prep log and stop; do not bend tests to fit.",
		handoffInstruction(id, false),
	}
}

// checkerBrief is the instruction set for an agent checking a code issue
// whose implementer logged ready for check.
func checkerBrief(id string) []string {
	return []string{
		"You are the checker, not the implementer: verify each criterion and the Definition of Done yourself, not from the implementer's log.",
		"Read the change: the branch or worktree the work log names, else git diff.",
		"Run the checks yourself and say which commands you ran.",
		"Check each met criterion with prep criterion " + id + " --check <n>, then complete with prep complete " + id + " [--commit <hash>].",
		"If something fails, send it back with prep log " + id + " 'Check failed: <what fails>' and stop without completing.",
		handoffInstruction(id, true),
	}
}

func handoffInstruction(id string, check bool) string {
	flags, file := "", "brief.md"
	if check {
		flags, file = " --check", "check-brief.md"
	}
	return "Working alone, follow prep guide " + id + ". To hand this pass off, run prep brief " + id + flags + " --out, then start a subagent or another harness with the one-line prompt \"Read .prep/local/handoff/" + id + "/" + file + " and follow it exactly. It tells you where to write your report.\" Import its report with prep handback " + id + flags + "; if the agent returned the report as its answer, pipe it verbatim into prep handback " + id + flags + " --report - and never ask it to work around a refusal or write the report itself. Keep implementer and checker passes separate: use prep brief " + id + " --check --out for the checker and prep handback " + id + " --check after checking knowledge updates and other tracker-only Definition of Done items yourself. Implementers and checkers follow the brief, not the workflow rules, and make no prep calls. Delegate when it pays (several issues, a cheaper model, a long session), not for one small issue."
}
