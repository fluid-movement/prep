package serve

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/palette"
	"github.com/fluid-movement/prep/internal/projects"
	"github.com/fluid-movement/prep/internal/testguard"
	"github.com/fluid-movement/prep/internal/view"
)

func TestMain(m *testing.M) {
	testguard.Main()
	if helperMain() {
		return
	}
	os.Exit(m.Run())
}

const testPort = 9239

// fixture builds a project: a parent with two children (one in progress)
// and a lone task, with two saved views. It has no .prep/local.
func fixture(t *testing.T, id string) (root string, ids map[string]string) {
	t.Helper()
	root = t.TempDir()
	st := mdstore.Open(root)
	if _, err := st.Init(id, "fixture"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	var entropy io.Reader = rand.NewChaCha8([32]byte{1})
	apply := func(plan func(*domain.Tree) (*domain.Change, error)) string {
		now = now.Add(time.Minute)
		tr, err := domain.Load(st, &okf.Store{Root: root})
		if err != nil {
			t.Fatal(err)
		}
		c, err := plan(tr)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Apply(c); err != nil {
			t.Fatal(err)
		}
		return c.IssueID
	}
	ids = map[string]string{}
	add := func(name, parent string) {
		ids[name] = apply(func(tr *domain.Tree) (*domain.Change, error) {
			return tr.PlanNew(domain.NewIssueInput{Title: name, Kind: domain.KindCode, Body: "body of " + name, Parent: parent, Entropy: entropy}, now)
		})
	}
	add("parent", "")
	add("alpha", ids["parent"])
	add("beta", ids["parent"])
	add("lone", "")
	cfg := domain.Config{Views: map[string]string{"Everything": "", "Parents": "--text parent"}, ViewOrder: []string{"Everything", "Parents"}}
	apply(func(tr *domain.Tree) (*domain.Change, error) { return tr.PlanConfig(cfg) })
	if err := os.RemoveAll(filepath.Join(root, mdstore.Dir, "local")); err != nil {
		t.Fatal(err)
	}
	return root, ids
}

const fixtureID = "01M4AAAAAAAAAAAAAAAAAAAAAA"

// newServer serves the given project roots as registered, keyed by ID.
func newServer(t *testing.T, ps ...projects.Project) (*Server, http.Handler) {
	t.Helper()
	s, err := New(Config{Build: "testbuild", Log: log.New(io.Discard, "", 0), Projects: func() ([]projects.Project, error) { return ps, nil }})
	if err != nil {
		t.Fatal(err)
	}
	return s, s.Handler(testPort)
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://127.0.0.1:9239"+path, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func fixtureServer(t *testing.T) (http.Handler, map[string]string) {
	root, ids := fixture(t, fixtureID)
	_, h := newServer(t, projects.Project{Root: root, ID: fixtureID, Name: "fixture"})
	return h, ids
}

func TestHostAndSiteGuard(t *testing.T) {
	h, _ := fixtureServer(t)
	cases := []struct {
		host, site string
		want       int
	}{
		{"127.0.0.1:9239", "", 200},
		{"localhost:9239", "", 200},
		{"127.0.0.1:9239", "same-origin", 200},
		{"127.0.0.1:9239", "none", 200},
		{"evil.example:9239", "", 403},
		{"127.0.0.1:1234", "", 403},
		{"127.0.0.1", "", 403},
		{"127.0.0.1:9239", "cross-site", 403},
		{"localhost:9239", "cross-site", 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = c.host
		if c.site != "" {
			r.Header.Set("Sec-Fetch-Site", c.site)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("Host %q Sec-Fetch-Site %q: status %d, want %d", c.host, c.site, w.Code, c.want)
		}
	}
}

func TestRunListensOnLoopbackOnly(t *testing.T) {
	ctx, cancel := contextWithCancel()
	defer cancel()
	var out syncBuffer
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, 0, &out, Config{Projects: func() ([]projects.Project, error) { return nil, nil }})
	}()
	var url string
	for range 100 {
		if s := out.String(); strings.Contains(s, "http://") {
			url = strings.TrimSpace(strings.TrimPrefix(s, "prep serve: "))
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("listening line = %q", out.String())
	}
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRoutesRenderAndNotFound(t *testing.T) {
	h, ids := fixtureServer(t)
	for path, want := range map[string]int{
		"/":                                      200,
		"/p/" + fixtureID + "/":                  200,
		"/p/" + fixtureID + "/i/" + ids["alpha"]: 200,
		"/p/nope/":                               404,
		"/p/" + fixtureID + "/i/nope":            404,
		"/p/nope/i/" + ids["alpha"]:              404,
		"/elsewhere":                             404,
		"/_prep/gallery":                         200,
	} {
		if w := get(h, path); w.Code != want {
			t.Errorf("%s: status %d, want %d", path, w.Code, want)
		}
	}
	if body := get(h, "/p/nope/").Body.String(); !strings.Contains(body, "Not found") {
		t.Error("the not-found page does not say so")
	}
}

func TestPanicIsRecoveredAndLogged(t *testing.T) {
	var logged bytes.Buffer
	s, err := New(Config{Build: "b", Log: log.New(&logged, "", 0), Projects: func() ([]projects.Project, error) { return nil, nil }})
	if err != nil {
		t.Fatal(err)
	}
	s.mux.HandleFunc("GET /_test/panic", func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := s.Handler(testPort)
	if w := get(h, "/_test/panic"); w.Code != 500 {
		t.Fatalf("status %d", w.Code)
	}
	if !strings.Contains(logged.String(), "boom") {
		t.Fatalf("panic not logged: %q", logged.String())
	}
	if w := get(h, "/"); w.Code != 200 {
		t.Fatal("the server did not survive the panic")
	}
}

var rowID = regexp.MustCompile(`<li class="row" id="([^"]+)"`)

func listedIDs(body string) []string {
	var out []string
	for _, m := range rowID.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

func rowsOf(t *testing.T, root string, q view.Query) []string {
	t.Helper()
	tr, err := domain.Load(mdstore.Open(root), &okf.Store{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	res, err := view.Rows(tr, q)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range res.Rows {
		ids = append(ids, r.ID)
	}
	return ids
}

func TestIssueListMatchesView(t *testing.T) {
	root, _ := fixture(t, fixtureID)
	_, h := newServer(t, projects.Project{Root: root, ID: fixtureID, Name: "fixture"})
	base := "/p/" + fixtureID + "/"
	cases := []struct {
		name, path string
		q          view.Query
	}{
		{"default view grouped", base, view.Query{}},
		{"tree", base + "?tree=1", view.Query{Tree: true}},
		{"second view", base + "?view=Parents&tree=1", view.Query{Flags: "--text parent", Tree: true}},
		{"view plus filter", base + "?view=Parents&q=alpha&tree=1", view.Query{Flags: "--text parent", Filter: "alpha", Tree: true}},
		{"filter alone", base + "?q=lone&tree=1", view.Query{Filter: "lone", Tree: true}},
	}
	for _, c := range cases {
		got := listedIDs(get(h, c.path).Body.String())
		want := rowsOf(t, root, c.q)
		if len(want) == 0 && c.name != "view plus filter" {
			t.Fatalf("%s: fixture has no rows", c.name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: page rows %v, view rows %v", c.name, got, want)
		}
	}
	if body := get(h, base+"?q=--nope").Body.String(); !strings.Contains(body, `role="alert"`) {
		t.Error("a bad filter shows no error")
	}
}

func TestProjectKeys(t *testing.T) {
	ps := []projects.Project{
		{Root: "/a/one", ID: "IDONE"},
		{Root: "/a/two", ID: "IDSHARED"},
		{Root: "/b/two", ID: "IDSHARED"},
		{Root: "/a/noid"},
	}
	es := keyed(ps)
	if es[0].Key != "IDONE" {
		t.Errorf("a lone ID is the key, got %q", es[0].Key)
	}
	if es[1].Key == "IDSHARED" || !strings.HasPrefix(es[1].Key, "IDSHARED-") || es[1].Key == es[2].Key {
		t.Errorf("clones sharing an ID need distinct suffixed keys: %q %q", es[1].Key, es[2].Key)
	}
	if !strings.HasPrefix(es[3].Key, "r-") || len(es[3].Key) < 4 {
		t.Errorf("no ID gives r-<hash>: %q", es[3].Key)
	}
	if keyed(ps)[3].Key != es[3].Key {
		t.Error("keys are not stable")
	}
}

func TestProjectsThatFailDoNotBreakTheOverview(t *testing.T) {
	good, ids := fixture(t, fixtureID)
	newer, _ := fixture(t, "01M4BBBBBBBBBBBBBBBBBBBBBB")
	pm := filepath.Join(newer, mdstore.Dir, "project.md")
	b, err := os.ReadFile(pm)
	if err != nil {
		t.Fatal(err)
	}
	b = regexp.MustCompile(`schema: \d+`).ReplaceAll(b, []byte("schema: 99"))
	if err := os.WriteFile(pm, b, 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "gone")
	noPrep := t.TempDir()
	_, h := newServer(t,
		projects.Project{Root: good, ID: fixtureID, Name: "good"},
		projects.Project{Root: newer, ID: "01M4BBBBBBBBBBBBBBBBBBBBBB", Name: "newer"},
		projects.Project{Root: missing, ID: "01M4CCCCCCCCCCCCCCCCCCCCCC", Name: "missing"},
		projects.Project{Root: noPrep, Name: "noprep"},
	)
	w := get(h, "/")
	if w.Code != 200 {
		t.Fatalf("overview status %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"good", "newer", "project uses schema 99", "not found at " + missing, "no .prep directory"} {
		if !strings.Contains(body, want) {
			t.Errorf("overview lacks %q", want)
		}
	}
	if w := get(h, "/p/"+fixtureID+"/i/"+ids["lone"]); w.Code != 200 {
		t.Errorf("the good project broke: %d", w.Code)
	}
	if w := get(h, "/p/01M4CCCCCCCCCCCCCCCCCCCCCC/"); w.Code != 404 || !strings.Contains(w.Body.String(), "not found at "+missing) {
		t.Errorf("a missing root: status %d", w.Code)
	}
	w = get(h, "/p/01M4BBBBBBBBBBBBBBBBBBBBBB/")
	if !strings.Contains(w.Body.String(), "project uses schema 99; this prep supports") {
		t.Errorf("a newer schema does not show the shared message: %s", w.Body.String())
	}
}

// tree lists every path under dir with its size and modification time.
func tree(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, p+" "+fi.ModTime().String()+" "+strconv.FormatInt(fi.Size(), 10))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReadsCreateNoFilesAndLeaveTheRegistryAlone(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root, ids := fixture(t, fixtureID)
	if _, err := projects.Add(root, time.Now()); err != nil {
		t.Fatal(err)
	}
	regPath, err := projects.Path()
	if err != nil {
		t.Fatal(err)
	}
	regBefore, err := os.ReadFile(regPath)
	if err != nil {
		t.Fatal(err)
	}
	before := tree(t, root)
	s, err := New(Config{Build: "b"})
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler(testPort)
	for _, p := range []string{"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/?view=Parents&q=alpha", "/p/" + fixtureID + "/i/" + ids["alpha"], "/_prep/gallery"} {
		if w := get(h, p); w.Code != 200 {
			t.Fatalf("%s: %d: %s", p, w.Code, w.Body.String())
		}
	}
	if _, err := os.Stat(filepath.Join(root, mdstore.Dir, "local")); err == nil {
		t.Fatal("serving created .prep/local")
	}
	if after := tree(t, root); !slices.Equal(before, after) {
		t.Fatalf("project files changed:\nbefore %v\nafter  %v", before, after)
	}
	regAfter, err := os.ReadFile(regPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(regBefore, regAfter) {
		t.Fatal("the registry changed")
	}
}

func TestRenderingRunsNoGit(t *testing.T) {
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "git-ran")
	script := "#!/bin/sh\ntouch " + marker + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	h, ids := fixtureServer(t)
	for _, p := range []string{"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/i/" + ids["parent"]} {
		get(h, p)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("rendering ran git")
	}
	if out, err := exec.Command("git", "x").CombinedOutput(); err == nil || string(out) != "" {
		t.Fatal("the fake git is not first on PATH")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("the fake git did not record its own run")
	}
}

func TestPrimitivesCarryEveryPaletteTokenForBothThemes(t *testing.T) {
	prim, err := primitives()
	if err != nil {
		t.Fatal(err)
	}
	light, _ := palette.Resolve(palette.Light)
	dark, _ := palette.Resolve(palette.Default)
	// The palette's decoration tones (subtle borders, the TUI's selection)
	// are not drawn by the web stylesheet, so it does not carry them.
	undrawn := map[string]bool{"subtle": true, "selection": true}
	for _, tok := range palette.Tokens() {
		if undrawn[tok] {
			if strings.Contains(prim, "--p-"+tok+":") {
				t.Errorf("primitives emit %s, which the web stylesheet does not draw", tok)
			}
			continue
		}
		want := "--p-" + tok + ": light-dark(" + light.Colors[tok].Hex + ", " + dark.Colors[tok].Hex + ");"
		if !strings.Contains(prim, want) {
			t.Errorf("primitives lack %q", want)
		}
	}
	s, _ := newServer(t)
	css := get(s.Handler(testPort), "/_prep/static/prep.css?v=testbuild")
	for _, tok := range palette.Tokens() {
		if !undrawn[tok] && !strings.Contains(css.Body.String(), "--p-"+tok+":") {
			t.Errorf("the stylesheet lacks token %s", tok)
		}
	}
}

func TestStylesheetLayersAndTiers(t *testing.T) {
	s, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	css := s.css
	if !strings.HasPrefix(css, "@layer reset, tokens, base, layout, components, utilities;") {
		t.Error("layer order is not declared first")
	}
	for _, l := range layers {
		if !strings.Contains(css, "@layer "+l+" {") {
			t.Errorf("no %s layer", l)
		}
	}
	for _, want := range []string{"color-scheme: light dark", "light-dark(", "color-mix(", "--space-4:", "--text:", "--fill:"} {
		if !strings.Contains(css, want) {
			t.Errorf("stylesheet lacks %q (primitives, roles, components, themes)", want)
		}
	}
	if strings.Contains(css, "-webkit-") || strings.Contains(css, "-moz-") {
		t.Error("vendor prefixes")
	}
}

var (
	inlineStyle = regexp.MustCompile(`(?i)\sstyle\s*=|<style[\s>]`)
	inlineJS    = regexp.MustCompile(`(?i)<script(?:\s[^>]*)?>\s*[^<\s]|\son[a-z]+\s*=`)
)

func TestPagesHaveNoInlineStylesOrScriptAndSendCSP(t *testing.T) {
	root, ids := fixture(t, fixtureID)
	_, h := newServer(t,
		projects.Project{Root: root, ID: fixtureID, Name: "fixture"},
		projects.Project{Root: "/does/not/exist", ID: "01M4CCCCCCCCCCCCCCCCCCCCCC", Name: "gone"},
	)
	for _, p := range []string{"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/?q=zzz", "/p/" + fixtureID + "/?tree=1", "/p/" + fixtureID + "/i/" + ids["parent"], "/p/nope/", "/_prep/gallery", "/nowhere"} {
		w := get(h, p)
		body := w.Body.String()
		if inlineStyle.MatchString(body) {
			t.Errorf("%s has inline style", p)
		}
		if inlineJS.MatchString(body) {
			t.Errorf("%s has inline script", p)
		}
		if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
			t.Errorf("%s: CSP %q", p, csp)
		}
		for _, bad := range []string{"http://", "https://", "//cdn"} {
			if strings.Contains(strings.ReplaceAll(body, "http://127.0.0.1", ""), bad) {
				t.Errorf("%s refers to %s", p, bad)
			}
		}
	}
}

func TestGalleryShowsEveryComponentInBothThemes(t *testing.T) {
	s, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	n := 0
	for _, ps := range s.pages {
		for _, tpl := range ps.t.Templates() {
			name, ok := strings.CutPrefix(tpl.Name(), "c-")
			if !ok {
				continue
			}
			n++
			if !strings.Contains(body, `data-c="`+name+`"`) {
				t.Errorf("the gallery does not show component %s", tpl.Name())
			}
		}
	}
	if n == 0 {
		t.Fatal("found no component templates")
	}
	for _, th := range []string{"light", "dark"} {
		if !strings.Contains(body, `data-theme="`+th+`"`) {
			t.Errorf("the gallery lacks the %s theme", th)
		}
	}
	for _, st := range stateNames {
		if !strings.Contains(body, `data-tone="`+string(st)+`"`) {
			t.Errorf("the gallery lacks the %s state", st)
		}
	}
	for _, want := range []string{`data-c="frame"`, `data-c="measure"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the gallery lacks %s", want)
		}
	}
	if ids := listedIDs(body); len(ids) != len(slices.Compact(slices.Sorted(slices.Values(ids)))) {
		t.Error("the gallery repeats row IDs")
	}
}

func TestEveryIssueRowAndDetailHaveACopyElement(t *testing.T) {
	h, ids := fixtureServer(t)
	list := get(h, "/p/"+fixtureID+"/").Body.String()
	if got, rows := strings.Count(list, "<prep-copy"), len(listedIDs(list)); got != rows || rows == 0 {
		t.Errorf("%d copy elements for %d rows", got, rows)
	}
	for _, id := range ids {
		if !strings.Contains(list, `<code class="id" title="`+id+`"><span class="id-head">`+id[:len(id)-shortIDLen]+`</span>`+id[len(id)-shortIDLen:]+`</code>`) {
			t.Errorf("row of %s does not carry its own ID to copy", id)
		}
	}
	detail := get(h, "/p/"+fixtureID+"/i/"+ids["alpha"]).Body.String()
	if !strings.Contains(detail, `<code class="id" title="`+ids["alpha"]+`"><span class="id-head">`+ids["alpha"][:len(ids["alpha"])-shortIDLen]+`</span>`) {
		t.Error("the detail page has no copy element for its issue")
	}
}

func TestAssetsAreEmbeddedAndVersioned(t *testing.T) {
	_, h := newServer(t)
	page := get(h, "/").Body.String()
	for _, want := range []string{`/_prep/static/prep.css?v=testbuild`, `/_prep/static/js/prep.js?v=testbuild`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	w := get(h, "/_prep/static/prep.css?v=testbuild")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("css: %d %v", w.Code, w.Header())
	}
	if w := get(h, "/_prep/static/prep.css"); strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Error("an unversioned asset is cached for good")
	}
	js := get(h, "/_prep/static/js/prep-copy.js")
	if js.Code != 200 || !strings.Contains(js.Body.String(), "navigator.clipboard.writeText") || !strings.Contains(js.Body.String(), "Cmd+C or Ctrl+C") {
		t.Errorf("copy module: %d", js.Code)
	}
	if w := get(h, "/_prep/static/js/prep.js"); w.Code != 200 || !strings.Contains(w.Body.String(), "prep-copy.js") {
		t.Error("entry module missing")
	}
	if w := get(h, "/_prep/static/js/missing.js"); w.Code != 404 {
		t.Errorf("missing asset: %d", w.Code)
	}
}

func TestServeNeverImportsCLIOrTUI(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if strings.HasSuffix(p, "/internal/cli") || strings.HasSuffix(p, "/internal/tui") {
			t.Errorf("internal/serve depends on %s", p)
		}
	}
}

// BenchmarkRenderIssueList renders the issue list of prep's own records from
// loaded data.
func BenchmarkRenderIssueList(b *testing.B) {
	root, err := filepath.Abs("../..")
	if err != nil {
		b.Fatal(err)
	}
	tr, err := load(root)
	if err != nil {
		b.Skipf("prep's own .prep: %v", err)
	}
	s, err := New(Config{Build: "b"})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	b.ReportMetric(float64(len(tr.Issues)), "issues")
	for range b.N {
		res, err := view.Rows(tr, view.Query{Tree: true})
		if err != nil {
			b.Fatal(err)
		}
		data := projectPage{Name: "prep"}
		for _, r := range res.Rows {
			data.Rows = append(data.Rows, rowFor(tr, "/p/x/", r.ID, r.Depth, r.Context))
		}
		w := httptest.NewRecorder()
		s.render(w, 200, "project", "prep", data)
		if w.Code != 200 {
			b.Fatal(w.Code)
		}
	}
}

func contextWithCancel() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

// syncBuffer is a bytes.Buffer safe for one writer and one reader.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

// routesOfEveryPage lists a URL for each page the server renders.
func routesOfEveryPage(ids map[string]string) []string {
	return []string{
		"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/i/" + ids["alpha"],
		"/p/" + fixtureID + "/k/", "/p/nope/", "/nowhere", "/_prep/gallery",
	}
}

func TestEveryPageUsesTheSharedFrame(t *testing.T) {
	h, _, ids := knowledgeServer(t)
	routes := routesOfEveryPage(ids)
	routes = append(routes, entryURL("/decisions/"+newDecision+".md"))
	for _, p := range routes {
		w := get(h, p)
		body := w.Body.String()
		if w.Code != 200 && w.Code != 404 {
			t.Errorf("%s: status %d", p, w.Code)
			continue
		}
		for _, want := range []string{
			`<header class="site-header"><div class="frame site-bar">`,
			`<nav class="crumbs" data-frame="crumbs"`,
			`<span class="live-dot" data-live-dot`,
			`<main class="frame page" data-frame="page">`,
			`<header class="page-head" data-frame="head">`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks the shared frame part %q", p, want)
			}
		}
		// The crumbs live in the header bar, not in a line of their own.
		if i, j := strings.Index(body, `<nav class="crumbs"`), strings.Index(body, `</header>`); i < 0 || i > j {
			t.Errorf("%s: the crumbs are not inside the site header", p)
		}
		head := body[strings.Index(body, `data-frame="head"`):]
		if !strings.Contains(head[:strings.Index(head, "</header>")], "<h1") {
			t.Errorf("%s: the title block has no h1", p)
		}
	}
}

func TestOnlyTheFrameSetsThePageWidth(t *testing.T) {
	files, err := fs.Glob(assets, "static/css/*.css")
	if err != nil || len(files) == 0 {
		t.Fatal("no css", err)
	}
	for _, f := range files {
		src, _ := assets.ReadFile(f)
		css := string(src)
		n := strings.Count(css, "--page-max")
		switch {
		case strings.HasSuffix(f, "/tokens.css") && n != 1:
			t.Errorf("%s defines --page-max %d times", f, n)
		case strings.HasSuffix(f, "/base.css") && n != 1:
			t.Errorf("%s uses --page-max %d times, want the frame rule only", f, n)
		case !strings.HasSuffix(f, "/tokens.css") && !strings.HasSuffix(f, "/base.css") && n != 0:
			t.Errorf("%s uses --page-max", f)
		}
		if strings.HasSuffix(f, "/components.css") || strings.HasSuffix(f, "/utilities.css") {
			for _, bad := range []string{"max-inline-size", "max-width", "--measure"} {
				if strings.Contains(css, bad) {
					t.Errorf("%s sets a width (%s); only the frame and the measure rule in base.css do", f, bad)
				}
			}
		}
	}
	for _, want := range []string{"prep-live { display: block; }", "inline-size: min(100%, var(--page-max))"} {
		src, _ := assets.ReadFile("static/css/base.css")
		if !strings.Contains(string(src), want) {
			t.Errorf("base.css lacks %q", want)
		}
	}
	tpls, _ := fs.Glob(assets, "templates/*.html")
	for _, f := range tpls {
		src, _ := assets.ReadFile(f)
		if re := regexp.MustCompile(`(?i)max-inline-size|max-width|page-max`); re.Match(src) {
			t.Errorf("%s sets a width", f)
		}
	}
}

func TestRowsHaveNoPermanentCopyButtonAndShareOneRowShape(t *testing.T) {
	h, _ := fixtureServer(t)
	list := get(h, "/p/"+fixtureID+"/").Body.String()
	if strings.Contains(list, ">Copy ID<") {
		t.Error("a row shows a visible Copy ID button")
	}
	if !strings.Contains(list, `class="copy-button" aria-label="Copy ID"`) || !strings.Contains(list, "<svg") {
		t.Error("a row lacks the icon copy action")
	}
	// The ID is a copy target and the icon is revealed by hover and focus.
	css := get(h, "/_prep/static/prep.css").Body.String()
	for _, want := range []string{"focus-within prep-copy .copy-button", ":hover prep-copy .copy-button"} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet lacks %q", want)
		}
	}
	js := get(h, "/_prep/static/js/prep-copy.js").Body.String()
	if !strings.Contains(js, `closest("button, code")`) {
		t.Error("clicking the ID does not copy")
	}
	kh, _, _ := knowledgeServer(t)
	k := get(kh, "/p/"+fixtureID+"/k/").Body.String()
	list = get(kh, "/p/"+fixtureID+"/").Body.String()
	// Issues render the shared row; knowledge renders the one-line entry
	// (kind glyph, age, muted description), which c-row cannot show.
	if !strings.Contains(list, `<li class="row"`) || !strings.Contains(list, `data-c="row"`) {
		t.Error("the issues list does not render the shared row")
	}
	if !strings.Contains(k, `data-c="entry"`) || strings.Contains(k, `data-c="row"`) {
		t.Error("the knowledge list does not render the one-line entry")
	}
	if strings.Contains(k, "<prep-copy") {
		t.Error("a knowledge row has a copy action")
	}
}

func TestStaticPagesHaveNoLiveStream(t *testing.T) {
	_, h := newServer(t)
	if body := get(h, "/_prep/gallery").Body.String(); !strings.Contains(body, `<prep-live build="testbuild" static>`) {
		t.Error("the gallery opens a stream")
	}
	if body := get(h, "/nope").Body.String(); !strings.Contains(body, " static>") {
		t.Error("the not-found page opens a stream")
	}
	if !strings.Contains(get(h, "/_prep/static/js/prep-live.js").Body.String(), `hasAttribute("static")`) {
		t.Error("prep-live ignores the static attribute")
	}
}
