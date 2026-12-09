package serve

import (
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/fluid-movement/prep/internal/domain"
	"golang.org/x/net/html"
)

// The tests in this file keep the component system honest: tokens in tiers,
// no CSS without markup, a gallery cell for every variant, sound headings
// and landmarks on every page, and every custom element loaded.

// cssFile is one stylesheet of the embedded assets.
type cssFile struct{ Name, Src string }

var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// allCSS is every embedded stylesheet, comments removed.
func allCSS(t *testing.T) []cssFile {
	t.Helper()
	var out []cssFile
	err := fs.WalkDir(assets, "static/css", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".css") {
			return err
		}
		src, err := assets.ReadFile(p)
		out = append(out, cssFile{p, cssComment.ReplaceAllString(string(src), "")})
		return err
	})
	if err != nil || len(out) == 0 {
		t.Fatal("no stylesheets", err)
	}
	return out
}

// cssPart is a selector (or at-rule prelude) or a declaration of a
// stylesheet.
type cssPart struct {
	Text string
	Decl bool
}

// cssParts splits CSS, native nesting included, into preludes (text before a
// brace) and declarations (text before a semicolon or a closing brace).
func cssParts(src string) []cssPart {
	var out []cssPart
	var b strings.Builder
	flush := func(decl bool) {
		if s := strings.TrimSpace(b.String()); s != "" {
			out = append(out, cssPart{s, decl})
		}
		b.Reset()
	}
	inString := byte(0)
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case inString != 0:
			b.WriteByte(c)
			if c == '\\' && i+1 < len(src) {
				i++
				b.WriteByte(src[i])
			} else if c == inString {
				inString = 0
			}
		case c == '"' || c == '\'':
			inString = c
			b.WriteByte(c)
		case c == '{':
			flush(false)
		case c == ';' || c == '}':
			flush(true)
		default:
			b.WriteByte(c)
		}
	}
	flush(true)
	return out
}

func TestComponentsUseRoleAndComponentTokensOnly(t *testing.T) {
	literal := regexp.MustCompile(`[0-9.]+(px|rem|ch)\b`)
	sized := regexp.MustCompile(`^(border[\w-]*|outline|box-shadow|(min-|max-)?(inline|block)-size|grid-template-columns|flex|flex-basis)$`)
	for _, f := range allCSS(t) {
		if f.Name == "static/css/tokens.css" {
			continue
		}
		for _, p := range cssParts(f.Src) {
			if !p.Decl {
				continue
			}
			if strings.Contains(p.Text, "var(--p-") || strings.Contains(p.Text, "var(--state-") {
				t.Errorf("%s: %q uses a primitive; use a role (--tone-*, --text-*, ...)", f.Name, p.Text)
			}
			prop, val, ok := strings.Cut(p.Text, ":")
			if !ok {
				continue
			}
			prop, val = strings.TrimSpace(prop), strings.TrimSpace(val)
			switch {
			case prop == "font-weight" && !strings.HasPrefix(val, "var(") && val != "inherit":
				t.Errorf("%s: %q is a literal font weight; use --weight-*", f.Name, p.Text)
			case prop == "line-height" && !strings.HasPrefix(val, "var(") && val != "inherit":
				t.Errorf("%s: %q is a literal line height; use --leading-*", f.Name, p.Text)
			case sized.MatchString(prop) && literal.MatchString(val):
				t.Errorf("%s: %q is a literal width or stroke; use a token", f.Name, p.Text)
			}
		}
	}
}

func TestNoTokenIsUnused(t *testing.T) {
	s, _ := newServer(t)
	css := s.css
	for _, f := range allCSS(t) {
		if path.Base(f.Name) == "gallery.css" {
			css += f.Src
		}
	}
	css = cssComment.ReplaceAllString(css, "")
	// Scripts may read a token too.
	js := ""
	files, _ := fs.Glob(assets, "static/js/prep-*.js")
	for _, f := range files {
		src, _ := assets.ReadFile(f)
		js += string(src)
	}
	defs := regexp.MustCompile(`(?m)(?:^|[;{\s])(--[a-z0-9-]+)\s*:`).FindAllStringSubmatch(css, -1)
	if len(defs) < 20 {
		t.Fatalf("found only %d tokens", len(defs))
	}
	for _, d := range defs {
		name := d[1]
		if !strings.Contains(css, "var("+name+")") && !strings.Contains(css, "var("+name+",") && !strings.Contains(js, name) {
			t.Errorf("token %s is defined and never used", name)
		}
	}
}

// emittedClasses and emittedData are what the templates (and the scripts,
// for classes) put on elements.
func emittedMarkup(t *testing.T) (classes, datac map[string]bool) {
	t.Helper()
	classes, datac = map[string]bool{}, map[string]bool{}
	classAttr := regexp.MustCompile(`class="([^"]*)"`)
	dataC := regexp.MustCompile(`data-c="([\w-]+)"`)
	for _, glob := range []string{"templates/*.html", "templates/c/*.html"} {
		files, err := fs.Glob(assets, glob)
		if err != nil || len(files) == 0 {
			t.Fatal("no templates", glob, err)
		}
		for _, f := range files {
			src, _ := assets.ReadFile(f)
			for _, m := range classAttr.FindAllStringSubmatch(string(src), -1) {
				for _, c := range strings.Fields(m[1]) {
					if !strings.Contains(c, "{{") && !strings.Contains(c, "}}") {
						classes[c] = true
					}
				}
			}
			for _, m := range dataC.FindAllStringSubmatch(string(src), -1) {
				datac[m[1]] = true
			}
		}
	}
	return classes, datac
}

func TestEveryCSSClassAndDataCHasMarkup(t *testing.T) {
	classes, datac := emittedMarkup(t)
	var js string
	files, _ := fs.Glob(assets, "static/js/prep-*.js")
	for _, f := range files {
		src, _ := assets.ReadFile(f)
		js += string(src)
	}
	class := regexp.MustCompile(`\.([A-Za-z_][\w-]*)`)
	dc := regexp.MustCompile(`\[data-c="([^"]+)"\]`)
	seen := 0
	for _, f := range allCSS(t) {
		for _, p := range cssParts(f.Src) {
			if p.Decl || strings.HasPrefix(p.Text, "@") {
				continue
			}
			for _, m := range class.FindAllStringSubmatch(p.Text, -1) {
				seen++
				c := m[1]
				if !classes[c] && !regexp.MustCompile(`["'\x60 ]`+regexp.QuoteMeta(c)+`["'\x60 ]`).MatchString(js) {
					t.Errorf("%s: class .%s has no template emitting it", f.Name, c)
				}
			}
			for _, m := range dc.FindAllStringSubmatch(p.Text, -1) {
				seen++
				if !datac[m[1]] {
					t.Errorf("%s: [data-c=%q] has no template emitting it", f.Name, m[1])
				}
			}
		}
	}
	if seen < 50 {
		t.Fatalf("found only %d selectors", seen)
	}
}

func TestSelectorScannerSeesNestedRules(t *testing.T) {
	got := cssParts(".a { color: red; & .b { x: 1 } @media (x) { .c { y: 2 } } content: \"{;}\"; }")
	var pre []string
	for _, p := range got {
		if !p.Decl {
			pre = append(pre, p.Text)
		}
	}
	if !slices.Equal(pre, []string{".a", "& .b", "@media (x)", ".c"}) {
		t.Errorf("preludes %q", pre)
	}
	if got[len(got)-1].Text != `content: "{;}"` {
		t.Errorf("last part %q", got[len(got)-1].Text)
	}
}

// TestGalleryHasACellForEveryVariant: every data-c a template emits is in
// the gallery, and so is every variant the Go code lists.
func TestGalleryHasACellForEveryVariant(t *testing.T) {
	_, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	_, datac := emittedMarkup(t)
	for c := range datac {
		if !strings.Contains(body, `data-c="`+c+`"`) {
			t.Errorf("the gallery has no cell for data-c=%q", c)
		}
	}
	var states, glyphs, groups, priorities []string
	for _, st := range stateNames {
		states = append(states, string(st))
		glyphs = append(glyphs, string(st))
	}
	for _, st := range groupOrder {
		groups = append(groups, string(st))
	}
	for _, p := range []domain.Priority{domain.PriorityCritical, domain.PriorityHigh, domain.PriorityLow} {
		priorities = append(priorities, "priority-"+string(p))
		glyphs = append(glyphs, "priority-"+string(p))
	}
	glyphs = append(glyphs, "blocked")
	variants := []struct {
		comp, attr string
		values     []string
	}{
		{"badge", "data-tone", append(slices.Clone(states), append(priorities, "kind")...)},
		{"glyph", "data-glyph", glyphs},
		{"group", "data-state", groups},
		{"card", "data-state", []string{"ok", "failed", "error"}},
		{"note", "data-tone", []string{"error", "warning", "muted"}},
		{"alert", "data-tone", []string{"error", "warning"}},
		{"row", "data-context", []string{"true", "false"}},
	}
	for _, v := range variants {
		for _, val := range v.values {
			re := regexp.MustCompile(`data-c="` + v.comp + `"[^>]*` + v.attr + `="` + regexp.QuoteMeta(val) + `"`)
			if !re.MatchString(body) {
				t.Errorf("the gallery has no %s with %s=%q", v.comp, v.attr, val)
			}
		}
	}
	// The gallery's own markup: the table bar's segments and the folded group.
	for _, want := range []string{`<rect data-tone="done"`, `<rect data-tone="active"`, `<rect data-tone="open"`, `<details class="group"`, `<section class="group"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the gallery lacks %s", want)
		}
	}
}

// pageOutline is what the structure test reads from a rendered page.
type pageOutline struct {
	Headings  []int
	ProseH1   int
	Mains     int
	Navs      []string // aria-label of each nav
	Landmarks []string // other landmark elements
}

func outline(t *testing.T, body string) pageOutline {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var o pageOutline
	attr := func(n *html.Node, key string) string {
		for _, a := range n.Attr {
			if a.Key == key {
				return a.Val
			}
		}
		return ""
	}
	var walk func(n *html.Node, prose bool)
	walk = func(n *html.Node, prose bool) {
		if n.Type == html.ElementNode {
			if slices.Contains(strings.Fields(attr(n, "class")), "prose") {
				prose = true
			}
			switch n.Data {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				o.Headings = append(o.Headings, int(n.Data[1]-'0'))
				if n.Data == "h1" && prose {
					o.ProseH1++
				}
			case "main":
				o.Mains++
			case "nav":
				o.Navs = append(o.Navs, attr(n, "aria-label"))
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, prose)
		}
	}
	walk(doc, false)
	return o
}

func TestEveryPageHasSoundHeadingsAndLandmarks(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	paths := []string{
		"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/?tree=1", "/p/" + fixtureID + "/i/" + ids["alpha"],
		"/p/" + fixtureID + "/i/" + ids["parent"], "/p/" + fixtureID + "/k/", entryURL("/decisions/" + newDecision + ".md"),
		entryURL("/decisions/" + oldDecision + ".md"), "/_prep/gallery", "/nowhere", "/p/nope/",
	}
	for _, p := range paths {
		w := get(h, p)
		if w.Code != 200 && w.Code != 404 {
			t.Errorf("%s: status %d", p, w.Code)
			continue
		}
		o := outline(t, w.Body.String())
		if countOf(o.Headings, 1) != 1 || len(o.Headings) == 0 || o.Headings[0] != 1 {
			t.Errorf("%s: want exactly one h1, first; headings %v", p, o.Headings)
		}
		for i := 1; i < len(o.Headings); i++ {
			if o.Headings[i] > o.Headings[i-1]+1 {
				t.Errorf("%s: heading level jumps from h%d to h%d (%v)", p, o.Headings[i-1], o.Headings[i], o.Headings)
				break
			}
		}
		if o.ProseH1 != 0 {
			t.Errorf("%s: an h1 inside prose", p)
		}
		if o.Mains != 1 {
			t.Errorf("%s: %d main landmarks", p, o.Mains)
		}
		seen := map[string]bool{}
		for _, label := range o.Navs {
			if label == "" {
				t.Errorf("%s: a nav has no aria-label", p)
			}
			if seen[label] && !strings.HasPrefix(p, "/_prep/gallery") {
				t.Errorf("%s: two navs are labelled %q", p, label)
			}
			seen[label] = true
		}
	}
}

func countOf(s []int, v int) int {
	n := 0
	for _, x := range s {
		if x == v {
			n++
		}
	}
	return n
}

// Text from a record never adds an h1 or skips a level on its page.
func TestRecordTextHeadingsStartBelowThePageTitle(t *testing.T) {
	got := string(markdown("# One\n\n## Two\n\n###### Six\n", links{base: "/p/x/"}))
	for _, want := range []string{"<h2>One</h2>", "<h3>Two</h3>", "<h6>Six</h6>"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lacks %s", got, want)
		}
	}
	if strings.Contains(got, "<h1") {
		t.Error("record text rendered an h1")
	}
}

func TestPrepJSImportsEveryCustomElement(t *testing.T) {
	entry, err := assets.ReadFile("static/js/prep.js")
	if err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(assets, "static/js/*.js")
	if err != nil || len(files) < 2 {
		t.Fatal("no scripts", err)
	}
	for _, f := range files {
		name := path.Base(f)
		if name == "prep.js" {
			continue
		}
		src, _ := assets.ReadFile(f)
		if !strings.Contains(string(src), "customElements.define(") {
			continue
		}
		if !regexp.MustCompile(`(?m)^\s*import\s+(?:[^;]*from\s+)?["']\./` + regexp.QuoteMeta(name) + `["']`).Match(entry) {
			t.Errorf("prep.js does not import %s, which defines a custom element", name)
		}
	}
}
