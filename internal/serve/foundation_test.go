package serve

import (
	"bytes"
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// execComponent renders one named component template with data.
func execComponent(t *testing.T, s *Server, name string, data any) string {
	t.Helper()
	var buf bytes.Buffer
	if err := s.pages["overview"].t.ExecuteTemplate(&buf, name, data); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// Only a card without data is an error; a card showing the last good data
// with a load error is not drawn with the error border.
func TestFailedCardHasNoErrorBorderOnlyACardWithoutDataDoes(t *testing.T) {
	s, _ := newServer(t)
	cases := map[string]struct {
		c    card
		want string
	}{
		"ok":     {card{Name: "a", Total: 1}, "ok"},
		"failed": {card{Name: "a", Total: 1, Failed: "disk on fire"}, "failed"},
		"error":  {card{Name: "a", Err: "not found"}, "error"},
	}
	for name, tc := range cases {
		html := execComponent(t, s, "c-card", tc.c)
		if !strings.Contains(html, `data-state="`+tc.want+`"`) {
			t.Errorf("%s card lacks data-state=%q:\n%s", name, tc.want, html)
		}
	}
	css, err := fs.ReadFile(assets, "static/css/components/card.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), ":has(") {
		t.Error("the card border still depends on its contents")
	}
	m := regexp.MustCompile(`(?s)&\[data-state="(\w+)"\]\s*\{[^}]*--card-border: var\(--danger\)`).FindAllStringSubmatch(string(css), -1)
	if len(m) != 1 || m[0][1] != "error" {
		t.Errorf("the error border must be set for data-state=error only, got %v", m)
	}
}

func TestCrumbsAreAnOrderedListWithTheCurrentPageMarked(t *testing.T) {
	s, _ := newServer(t)
	html := execComponent(t, s, "c-crumbs", []crumb{{"Projects", "/"}, {"p", "/p/x/"}, {"Issue", ""}})
	for _, want := range []string{`<ol data-c="crumbs">`, `<li><a href="/">Projects</a></li>`, `<li aria-current="page">Issue</li>`} {
		if !strings.Contains(html, want) {
			t.Errorf("crumbs lack %q:\n%s", want, html)
		}
	}
	if strings.Count(html, "aria-current") != 1 {
		t.Errorf("exactly the last item is current:\n%s", html)
	}
	if got := strings.TrimSpace(execComponent(t, s, "c-crumbs", []crumb(nil))); got != "" {
		t.Errorf("an empty trail renders %q", got)
	}
}

func TestEveryComponentIsOneTemplateFileAndOneCSSFile(t *testing.T) {
	files, err := fs.Glob(assets, "templates/c/*.html")
	if err != nil || len(files) == 0 {
		t.Fatal("no component templates", err)
	}
	noCSS := map[string]bool{"failed": true, "time": true} // drawn by the alert, and plain text
	for _, f := range files {
		name := strings.TrimSuffix(strings.TrimPrefix(f, "templates/c/"), ".html")
		src, _ := assets.ReadFile(f)
		if !strings.Contains(string(src), `{{define "c-`+name+`"}}`) {
			t.Errorf("%s does not define c-%s", f, name)
		}
		if noCSS[name] {
			continue
		}
		if _, err := fs.Stat(assets, "static/css/components/"+name+".css"); err != nil {
			t.Errorf("component %s has no css/components/%s.css", name, name)
		}
	}
}

func TestGalleryCSSIsServedOnlyToTheGalleryPage(t *testing.T) {
	s, h := newServer(t)
	if strings.Contains(s.css, ".gallery-theme") {
		t.Error("prep.css carries the gallery CSS")
	}
	for p, want := range map[string]bool{"/_prep/gallery": true, "/": false, "/nowhere": false} {
		got := strings.Contains(get(h, p).Body.String(), `/_prep/static/gallery.css?v=testbuild`)
		if got != want {
			t.Errorf("%s links the gallery CSS: %v, want %v", p, got, want)
		}
	}
	w := get(h, "/_prep/static/gallery.css?v=testbuild")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") || !strings.Contains(w.Body.String(), ".gallery-theme") {
		t.Errorf("gallery.css: %d", w.Code)
	}
	if w := get(h, "/_prep/static/nothing.css"); w.Code != 404 {
		t.Errorf("unknown sheet: %d", w.Code)
	}
}

func TestPageRegistryCarriesTheStaticFlag(t *testing.T) {
	s, _ := newServer(t)
	for _, d := range pageDefs {
		if s.pages[d.Name] == nil || s.pages[d.Name].def.Static != d.Static {
			t.Errorf("page %s is not registered as defined", d.Name)
		}
	}
	if !s.pages["gallery"].def.Static || !s.pages["notfound"].def.Static || s.pages["project"].def.Static {
		t.Error("static flags are wrong")
	}
}
