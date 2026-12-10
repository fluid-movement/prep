package serve

import (
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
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

// lengthLiteral is a length written as a number with a unit.
var lengthLiteral = regexp.MustCompile(`(^|[^\w.-])(-?[0-9]*\.?[0-9]+)(px|rem|em|ch)\b`)

// primitiveUse finds var(--p-...) and var(--state-...), whatever the spacing.
var primitiveUse = regexp.MustCompile(`var\(\s*--(p|state)-`)

// varFallback is a var(--x, fallback): the fallback may be literal.
var varFallback = regexp.MustCompile(`var\(\s*--[\w-]+\s*,[^)]*\)`)

// literalLengths are the lengths in a declaration value that are neither 0,
// a 1px hairline nor the fallback of a var().
func literalLengths(val string) []string {
	val = varFallback.ReplaceAllString(val, "")
	var out []string
	for _, m := range lengthLiteral.FindAllStringSubmatch(val, -1) {
		if n, _ := strconv.ParseFloat(m[2], 64); n == 0 || (m[2] == "1" && m[3] == "px") {
			continue
		}
		out = append(out, m[2]+m[3])
	}
	return out
}

// TestComponentsUseRoleAndComponentTokensOnly: no primitive tokens, and no
// literal length (viewport units are not design lengths), font weight or line height in a component (tokens.css
// defines them). Every length property is checked.
func TestComponentsUseRoleAndComponentTokensOnly(t *testing.T) {
	for _, f := range allCSS(t) {
		if f.Name == "static/css/tokens.css" {
			continue
		}
		for _, p := range cssParts(f.Src) {
			if !p.Decl {
				continue
			}
			if primitiveUse.MatchString(p.Text) {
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
			case len(literalLengths(val)) > 0:
				t.Errorf("%s: %q has a literal length %v; use a token", f.Name, p.Text, literalLengths(val))
			}
		}
	}
}

func TestLiteralLengthScanner(t *testing.T) {
	for val, want := range map[string]int{
		"0": 0, "1px solid var(--x)": 0, "var(--x, 2rem)": 0, "2px solid red": 1, "calc(var(--a) - 0.25rem)": 1,
		"max(40ch, 10%)": 1, "-0.5em": 1, "var( --a , 3px) 4px": 1, "0.0rem": 0,
	} {
		if got := len(literalLengths(val)); got != want {
			t.Errorf("%q: %d literals, want %d", val, got, want)
		}
	}
	if !primitiveUse.MatchString("var( --p-red)") || primitiveUse.MatchString("var(--pad)") {
		t.Error("primitive matcher")
	}
}

var varRef = regexp.MustCompile(`var\(\s*(--[\w-]+)`)

// usedTokens is the set of custom properties that reach a real property: a
// token counts as used when a var() in a non-custom declaration, or a
// script, names it, or when a used token's own value names it. A token only
// another dead token refers to is dead.
func usedTokens(css, js string) (defs map[string][]string, used map[string]bool) {
	defs, used = map[string][]string{}, map[string]bool{}
	for _, p := range cssParts(css) {
		if !p.Decl {
			continue
		}
		prop, val, ok := strings.Cut(p.Text, ":")
		if !ok {
			continue
		}
		prop = strings.TrimSpace(prop)
		if strings.HasPrefix(prop, "--") {
			defs[prop] = append(defs[prop], val)
			continue
		}
		for _, m := range varRef.FindAllStringSubmatch(val, -1) {
			used[m[1]] = true
		}
	}
	for name := range defs {
		// A name ends at a character that cannot be in one, so --space-1
		// is not found in --space-10.
		if regexp.MustCompile(`(^|[^\w-])` + regexp.QuoteMeta(name) + `($|[^\w-])`).MatchString(js) {
			used[name] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for name := range used {
			for _, val := range defs[name] {
				for _, m := range varRef.FindAllStringSubmatch(val, -1) {
					if !used[m[1]] {
						used[m[1]] = true
						changed = true
					}
				}
			}
		}
	}
	return defs, used
}

// awaitingRound4 are the tokens of the round 4 token block that issues B, C
// and D start using (lists, detail pages, overview and states), and the
// palette primitives the web stylesheet does not draw. Issue E removes the
// round 4 entries when the consistency enforcement lands.
var awaitingRound4 = map[string]bool{
	"--p-subtle": true, "--p-selection": true,
	"--space-px": true, "--space-12": true, "--stroke-icon": true, "--radius-3": true,
	"--bg-subtle": true, "--text-display": true,
	"--row-height": true, "--group-height": true, "--col-id": true,
	"--rail-label": true, "--filter-width": true,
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
		js += stripJSComments(string(src))
	}
	defs, used := usedTokens(css, js)
	if len(defs) < 20 {
		t.Fatalf("found only %d tokens", len(defs))
	}
	for name := range defs {
		if !used[name] && !awaitingRound4[name] {
			t.Errorf("token %s is defined and never used (or only by other unused tokens)", name)
		}
	}
}

func TestTokenUseIsTransitiveAndPrefixSafe(t *testing.T) {
	defs, used := usedTokens(":root { --a: var(--b); --b: 1; --dead: var(--deader); --deader: 2; --space-1: 1; --space-10: 2; } p { margin: var(--a); }", "x('--space-10')")
	if !used["--a"] || !used["--b"] || used["--dead"] || used["--deader"] {
		t.Errorf("transitive use wrong: %v of %v", used, defs)
	}
	if used["--space-1"] || !used["--space-10"] {
		t.Errorf("a script naming --space-10 must not use --space-1: %v", used)
	}
}

// stripJSComments removes // and /* */ comments, leaving string and
// template literals alone.
func stripJSComments(src string) string {
	var b strings.Builder
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case c == '"' || c == '\'' || c == '`':
			j := i + 1
			for j < len(src) && src[j] != c {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			b.WriteString(src[i:min(j+1, len(src))])
			i = j
		case c == '/' && i+1 < len(src) && src[i+1] == '/' && (i == 0 || src[i-1] != '\\'):
			for i < len(src) && src[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			i += end + 3
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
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

var jsString = regexp.MustCompile("\"[^\"\\n]*\"|'[^'\\n]*'|`[^`]*`")

// scriptUsesClass says whether (comment-free) script code names a class the
// way code does: in a selector string (".class") or as a token of a string
// given to className or classList. A word in a help text or a comment does
// not count.
func scriptUsesClass(js, class string) bool {
	sel := regexp.MustCompile(`\.` + regexp.QuoteMeta(class) + `($|[^\w-])`)
	for _, line := range strings.Split(js, "\n") {
		for _, lit := range jsString.FindAllString(line, -1) {
			lit = lit[1 : len(lit)-1]
			if sel.MatchString(lit) {
				return true
			}
			if strings.Contains(line, "className") || strings.Contains(line, "classList") {
				if slices.Contains(strings.Fields(lit), class) {
					return true
				}
			}
		}
	}
	return false
}

func TestScriptClassUseIgnoresCommentsAndHelpText(t *testing.T) {
	js := stripJSComments("// .row-title in a comment\n/* .block */ const help = 'Open the selected row-title';\nx.querySelector(\".real-one\"); y.className = \"copy-live other\";\n")
	for class, want := range map[string]bool{"row-title": false, "block": false, "real-one": true, "copy-live": true, "other": true, "row": false} {
		if got := scriptUsesClass(js, class); got != want {
			t.Errorf("class %q: %v, want %v", class, got, want)
		}
	}
}

func TestEveryCSSClassAndDataCHasMarkup(t *testing.T) {
	classes, datac := emittedMarkup(t)
	var js string
	files, _ := fs.Glob(assets, "static/js/prep-*.js")
	for _, f := range files {
		src, _ := assets.ReadFile(f)
		js += stripJSComments(string(src)) + "\n"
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
				if !classes[c] && !scriptUsesClass(js, c) {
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

func attrOf(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attrOf(n, "class")), class)
}

// descendants calls f for n and every element below it.
func descendants(n *html.Node, f func(*html.Node)) {
	if n.Type == html.ElementNode {
		f(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		descendants(c, f)
	}
}

// galleryCells splits the gallery into its cells, per theme: a cell is an h3
// and the siblings after it up to the next h3 in a .gallery-theme section. A
// cell is named by its h3 up to the first " (", with dashes for spaces
// ("table bar" is "table-bar").
func galleryCells(t *testing.T, body string) map[string]map[string][]*html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string][]*html.Node{}
	descendants(doc, func(n *html.Node) {
		if n.Data != "section" || !hasClass(n, "gallery-theme") {
			return
		}
		cells := map[string][]*html.Node{}
		out[attrOf(n, "data-theme")] = cells
		var name string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			if c.Data == "h3" {
				var text strings.Builder
				descendants(c, func(e *html.Node) {
					for x := e.FirstChild; x != nil; x = x.NextSibling {
						if x.Type == html.TextNode {
							text.WriteString(x.Data)
						}
					}
				})
				name, _, _ = strings.Cut(text.String(), " (")
				name = strings.ReplaceAll(strings.TrimSpace(name), " ", "-")
				cells[name] = nil
				continue
			}
			if name != "" {
				cells[name] = append(cells[name], c)
			}
		}
	})
	return out
}

// cellElements are the elements of a cell with data-c=comp.
func cellElements(nodes []*html.Node, comp string) []*html.Node {
	var out []*html.Node
	for _, n := range nodes {
		descendants(n, func(e *html.Node) {
			if attrOf(e, "data-c") == comp {
				out = append(out, e)
			}
		})
	}
	return out
}

// TestGalleryHasACellForEveryVariant: every data-c a template emits has its
// own cell in each theme (named for it, and holding it), and so does every
// variant the Go code lists. A component the site header or the page frame
// shows does not count as shown.
func TestGalleryHasACellForEveryVariant(t *testing.T) {
	_, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	_, datac := emittedMarkup(t)
	cells := galleryCells(t, body)
	if len(cells) != 2 {
		t.Fatalf("the gallery has themes %v, want light and dark", slices.Collect(maps.Keys(cells)))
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
		{"note", "data-tone", []string{"error", "warning", "muted"}},
		{"alert", "data-tone", []string{"error", "warning"}},
		{"row", "data-context", []string{"true", "false"}},
		{"table-bar", "data-tone", []string{"done", "active", "open"}},
	}
	for theme, byName := range cells {
		for c := range datac {
			if len(cellElements(byName[c], c)) == 0 {
				t.Errorf("%s: the gallery has no cell %q holding data-c=%q", theme, c, c)
			}
		}
		for _, v := range variants {
			have := map[string]bool{}
			var els []*html.Node
			for _, n := range byName[v.comp] {
				descendants(n, func(e *html.Node) {
					if v.comp == "table-bar" && e.Data == "rect" || attrOf(e, "data-c") == v.comp {
						els = append(els, e)
					}
				})
			}
			for _, e := range els {
				have[attrOf(e, v.attr)] = true
			}
			for _, val := range v.values {
				if !have[val] {
					t.Errorf("%s: the %s cell has no %s=%q", theme, v.comp, v.attr, val)
				}
			}
		}
		// The folded and the open group, as elements of the group cell.
		var details, sections int
		for _, e := range cellElements(byName["group"], "group") {
			switch e.Data {
			case "details":
				details++
			case "section":
				sections++
			}
		}
		if details == 0 || sections == 0 {
			t.Errorf("%s: the group cell lacks a folded (%d) or an open (%d) group", theme, details, sections)
		}
	}
}

// emittedAttrValues are the values the code behind the templates gives to
// data attributes that templates fill from Go (a state, a tone, a glyph).
func emittedAttrValues() map[string]map[string]bool {
	set := func(v ...string) map[string]bool {
		m := map[string]bool{}
		for _, x := range v {
			m[x] = true
		}
		return m
	}
	var states, glyphs, tones []string
	for _, st := range stateNames {
		states = append(states, string(st))
		glyphs = append(glyphs, string(st))
		tones = append(tones, string(st))
	}
	for _, p := range []domain.Priority{domain.PriorityCritical, domain.PriorityHigh, domain.PriorityMedium, domain.PriorityLow} {
		glyphs = append(glyphs, "priority-"+string(p))
		tones = append(tones, "priority-"+string(p))
	}
	for _, st := range groupOrder {
		states = append(states, string(st))
	}
	return map[string]map[string]bool{
		"data-state":   set(states...),
		"data-glyph":   set(append(glyphs, "blocked")...),
		"data-tone":    set(append(tones, "kind", "error", "warning", "muted", "done", "active", "open")...),
		"data-kind":    set("decision", "finding"),
		"data-depth":   set("0", "1", "2", "3", "4", "5", "6", "7", "8", "9"),
		"data-context": set("true", "false"),
		"data-checked": set("true", "false"),
		"data-preview": set("hover"),
		"data-theme":   set("light", "dark"),
	}
}

var cssAttr = regexp.MustCompile(`\[(data-[\w-]+)(?:[~|^$*]?="([^"]*)")?\]`)

// TestCSSAttributeSelectorsNameEmittedValues: a selector on a data attribute
// (and its value) matches something a template, a script or a Go value list
// puts on an element, so a renamed state or tone cannot leave dead CSS.
func TestCSSAttributeSelectorsNameEmittedValues(t *testing.T) {
	var tpl, js string
	for _, glob := range []string{"templates/*.html", "templates/c/*.html", "static/js/prep-*.js"} {
		files, _ := fs.Glob(assets, glob)
		for _, f := range files {
			src, _ := assets.ReadFile(f)
			if strings.HasSuffix(f, ".js") {
				js += stripJSComments(string(src))
			} else {
				tpl += string(src)
			}
		}
	}
	listed := emittedAttrValues()
	seen := 0
	for _, f := range allCSS(t) {
		for _, p := range cssParts(f.Src) {
			if p.Decl || strings.HasPrefix(p.Text, "@") {
				continue
			}
			for _, m := range cssAttr.FindAllStringSubmatch(p.Text, -1) {
				attr, val := m[1], m[2]
				if attr == "data-c" {
					continue
				}
				seen++
				inTpl := strings.Contains(tpl, attr+`="`+val+`"`) || strings.Contains(tpl, attr+"=")
				name := strings.TrimPrefix(attr, "data-")
				inJS := strings.Contains(js, attr) || strings.Contains(js, "dataset."+name) || strings.Contains(js, "data-"+name)
				if val == "" {
					if !inTpl && !inJS {
						t.Errorf("%s: [%s] is never put on an element", f.Name, attr)
					}
					continue
				}
				if _, ok := listed[attr]; ok && !listed[attr][val] && !strings.Contains(tpl, attr+`="`+val+`"`) && !strings.Contains(js, `"`+val+`"`) {
					t.Errorf("%s: [%s=%q] names a value nothing emits", f.Name, attr, val)
				} else if !ok && !strings.Contains(tpl, attr+`="`+val+`"`) && !strings.Contains(js, `"`+val+`"`) {
					t.Errorf("%s: [%s=%q] is never put on an element", f.Name, attr, val)
				}
			}
		}
	}
	if seen < 30 {
		t.Fatalf("found only %d attribute selectors", seen)
	}
}

// TestDOMIDsAreUniqueAndStable: the live morph keeps a row by its id, so on
// every page the ids are unique, every row and entry has one, and a second
// render gives the same ids in the same order.
func TestDOMIDsAreUniqueAndStable(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	paths := []string{
		"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/?tree=1", "/p/" + fixtureID + "/k/",
		"/p/" + fixtureID + "/i/" + ids["alpha"], "/p/" + fixtureID + "/i/" + ids["parent"],
		entryURL("/decisions/" + newDecision + ".md"), "/_prep/gallery",
	}
	collect := func(body string) (all []string, missing int) {
		doc, err := html.Parse(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		descendants(doc, func(n *html.Node) {
			id := attrOf(n, "id")
			if id != "" {
				all = append(all, id)
			}
			if c := attrOf(n, "data-c"); (c == "row" || c == "entry") && id == "" {
				missing++
			}
		})
		return all, missing
	}
	for _, p := range paths {
		first, missing := collect(get(h, p).Body.String())
		second, _ := collect(get(h, p).Body.String())
		if len(first) == 0 {
			t.Errorf("%s: no ids at all", p)
		}
		if missing != 0 {
			t.Errorf("%s: %d rows or entries have no id", p, missing)
		}
		seen := map[string]bool{}
		for _, id := range first {
			if seen[id] {
				t.Errorf("%s: id %q is used twice", p, id)
			}
			seen[id] = true
		}
		if !slices.Equal(first, second) {
			t.Errorf("%s: ids differ between two renders:\n%v\n%v", p, first, second)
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
