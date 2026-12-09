package serve

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/view"
)

// detailBlock is one part of the main column of a detail: a section, the
// acceptance checklist or the history timeline.
type detailBlock struct {
	Section   *section
	Checklist *checklist
	Timeline  *timeline
}

type issuePage struct {
	ProjectName, ProjectHref string
	Title                    string
	Failed                   string
	// Meta is the state, kind and priority the narrow detail shows in one
	// line under the title.
	Meta []badge
	Main []detailBlock
	Rail rail
}

func (p issuePage) crumbs() []crumb {
	return []crumb{{"Projects", "/"}, {p.ProjectName, p.ProjectHref}, {p.Title, ""}}
}

// recentEvents is how many history events show before the rest fold away.
const recentEvents = 5

func (s *Server) issuePage(w http.ResponseWriter, r *http.Request) {
	e, t, loadErr, ok := s.lookup(w, r.PathValue("key"))
	if !ok {
		return
	}
	id := r.PathValue("id")
	d := view.IssueDetail(t, id)
	if d == nil {
		s.notFoundIn(w, e, "issues", "No issue "+id+" in "+e.Name+".")
		return
	}
	base := projectHref(e.Key)
	p := issuePage{ProjectName: e.Name, ProjectHref: base, Title: d.Title, Rail: issueRail(t, base, d)}
	p.Meta = p.Rail.meta()
	if loadErr != nil {
		p.Failed = loadErr.Error()
	}
	for _, sec := range d.Sections {
		switch {
		case sec.Title == "Acceptance" && len(t.Issues[id].Criteria) > 0:
			p.Main = append(p.Main, detailBlock{Checklist: acceptance(t.Issues[id].Criteria, base)})
		case sec.Title == "History":
			if tl := historyTimeline(sec.Body, links{base: base, from: sec.Base}); tl != nil {
				p.Main = append(p.Main, detailBlock{Timeline: tl})
				continue
			}
			p.Main = append(p.Main, detailBlock{Section: &section{sec.Title, markdown(sec.Body, links{base: base, from: sec.Base})}})
		default:
			body := markdown(dropHeading(sec.Body, sec.Title), links{base: base, from: sec.Base})
			p.Main = append(p.Main, detailBlock{Section: &section{sec.Title, body}})
		}
	}
	s.render(w, http.StatusOK, "issue", d.Title, p)
}

// acceptance is the criteria as a checklist with the count checked.
func acceptance(crit []domain.Criterion, base string) *checklist {
	c := &checklist{Title: "Acceptance", Progress: progress{Total: len(crit)}}
	for _, x := range crit {
		if x.Checked {
			c.Progress.Done++
		}
		c.Items = append(c.Items, checkItem{Text: inlineMarkdown(x.Text, links{base: base, from: "/"}), Checked: x.Checked})
	}
	return c
}

// issueRail is the issue's facts: state, kind, priority, tags, ID, claim,
// notes, then its parent, children and linked knowledge.
func issueRail(t *domain.Tree, base string, d *view.Detail) rail {
	id := d.ID
	i := t.Issues[id]
	r := rail{Facts: []railFact{
		{Meta: true, Label: "State", Badges: []badge{{string(d.State), string(d.State)}}},
		{Meta: true, Label: "Kind", Badges: []badge{{string(d.Kind), "kind"}}},
	}}
	if resolved := d.State == domain.StateDone || d.State == domain.StateDropped; i.Priority != "" && !resolved {
		r.Facts = append(r.Facts, railFact{Meta: true, Label: "Priority", Badges: []badge{{string(i.Priority), "priority-" + string(i.Priority)}}})
	}
	if len(d.Tags) > 0 {
		r.Facts = append(r.Facts, railFact{Label: "Tags", Tags: d.Tags})
	}
	r.Facts = append(r.Facts, railFact{Label: "ID", Copy: id})
	if c := i.Claim; c != nil {
		at := c.At
		r.Facts = append(r.Facts, railFact{Label: "Claimed", Text: "by " + c.By, At: &at})
	}
	if d.Stale {
		r.Notes = append(r.Notes, note{"stale", "error"})
	}
	if d.Blocked {
		r.Notes = append(r.Notes, note{"blocked", "warning"})
	}
	if par := i.Parent; par != "" && t.Issues[par] != nil {
		pr := progressOf(t, par)
		l := issueLink(t.Issues[par].Title, base+"i/"+url.PathEscape(par), t.State(par))
		l.Progress = pr
		r.Groups = append(r.Groups, railGroup{Title: "Parent", Links: []railLink{l}})
	}
	if len(t.Children(id)) > 0 {
		g := railGroup{Title: "Children", Progress: progressOf(t, id)}
		for _, c := range t.Children(id) {
			g.Links = append(g.Links, issueLink(t.Issues[c].Title, base+"i/"+url.PathEscape(c), t.State(c)))
		}
		r.Groups = append(r.Groups, g)
	}
	if len(d.Knowledge) > 0 {
		g := railGroup{Title: "Knowledge"}
		for _, e := range d.Knowledge {
			g.Links = append(g.Links, railLink{Title: e.Title, Href: entryHref(base, e.Path)})
		}
		r.Groups = append(r.Groups, g)
	}
	return r
}

// progressOf is the progress of the children of an issue, with the dropped
// ones counted as finished, as the lists count them.
func progressOf(t *domain.Tree, id string) *progress {
	if len(t.Children(id)) == 0 {
		return nil
	}
	p := t.ChildProgress(id)
	return &progress{p.Done + p.Dropped, p.Total}
}

// historyTimeline reads the work log as a timeline, newest first. A log
// with no dated lines is not a timeline: it returns nil and shows as text.
// Text before the first dated line is kept as the timeline's preamble.
func historyTimeline(src string, l links) *timeline {
	type raw struct {
		at    time.Time
		lines []string
	}
	var events []*raw
	var preamble []string
	for _, line := range strings.Split(src, "\n") {
		if rest, ok := strings.CutPrefix(line, "- "); ok {
			if stamp, text, ok := strings.Cut(rest, " "); ok {
				if at, err := time.Parse(time.RFC3339, stamp); err == nil {
					events = append(events, &raw{at: at, lines: []string{text}})
					continue
				}
			}
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if n := len(events); n > 0 {
			events[n-1].lines = append(events[n-1].lines, line)
		} else {
			preamble = append(preamble, line)
		}
	}
	if len(events) == 0 {
		return nil
	}
	var all []timeEvent
	for k := len(events) - 1; k >= 0; k-- {
		ev := events[k]
		te := timeEvent{At: ev.at, Block: len(ev.lines) > 1}
		if te.Block {
			te.Text = markdown(strings.Join(ev.lines, "\n"), l)
		} else {
			te.Text = inlineMarkdown(ev.lines[0], l)
		}
		all = append(all, te)
	}
	tl := &timeline{Recent: all}
	if len(preamble) > 0 {
		tl.Preamble = markdown(strings.Join(preamble, "\n"), l)
	}
	if len(all) > recentEvents {
		tl.Recent, tl.Older = all[:recentEvents], all[recentEvents:]
	}
	return tl
}
