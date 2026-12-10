package serve

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/palette"
)

//go:embed templates static
var assets embed.FS

// layers are the cascade layers in order. A layer's CSS is static/css/<name>.css
// (if present) followed by the files in static/css/<name>/ in sorted order, so
// each unit is one file and implementers touch disjoint files. The tokens
// layer also carries the primitives generated from the palette.
var layers = []string{"reset", "tokens", "base", "layout", "components", "utilities"}

// pageSheets are stylesheets of their own, linked only by the pages that list
// them in the registry; they are not part of prep.css. Each is the file
// static/css/components/<name>.css, wrapped in the components layer.
var pageSheets = []string{"gallery"}

// themes maps the two color schemes to the palette that draws them.
var themes = struct{ Light, Dark string }{Light: palette.Light, Dark: palette.Default}

// layerSource is the concatenated CSS of one layer.
func layerSource(l string) (string, error) {
	var b strings.Builder
	if src, err := assets.ReadFile("static/css/" + l + ".css"); err == nil {
		b.Write(src)
	}
	files, err := fs.Glob(assets, "static/css/"+l+"/*.css")
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	for _, f := range files {
		if slices.Contains(pageSheets, strings.TrimSuffix(path.Base(f), ".css")) {
			continue
		}
		src, err := assets.ReadFile(f)
		if err != nil {
			return "", err
		}
		b.WriteString("\n")
		b.Write(src)
	}
	return b.String(), nil
}

// stylesheet joins the layers into the one stylesheet pages link: the layer
// order, then each layer's files wrapped in the layer. The tokens layer
// starts with the generated primitives.
func stylesheet() (string, error) {
	var b strings.Builder
	b.WriteString("@layer " + strings.Join(layers, ", ") + ";\n")
	for _, l := range layers {
		src, err := layerSource(l)
		if err != nil {
			return "", err
		}
		prim := ""
		if l == "tokens" {
			if prim, err = primitives(); err != nil {
				return "", err
			}
		}
		fmt.Fprintf(&b, "\n@layer %s {\n%s\n%s}\n", l, prim, src)
	}
	return b.String(), nil
}

// pageSheetCSS is the stylesheet of one page-only sheet, in the components
// layer.
func pageSheetCSS(name string) (string, error) {
	src, err := assets.ReadFile("static/css/components/" + name + ".css")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("@layer components {\n%s}\n", src), nil
}

// primitives generates the palette tier of the tokens: every palette token
// as --p-<token>: light-dark(<light>, <dark>) (except the subtle and selection
// tones, which the web stylesheet does not draw), and the state colors drawn
// from the same tokens as the TUI draws them.
func primitives() (string, error) {
	light, err := palette.Resolve(themes.Light)
	if err != nil {
		return "", err
	}
	dark, err := palette.Resolve(themes.Dark)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(":root {\n\tcolor-scheme: light dark;\n")
	for _, t := range palette.Tokens() {
		if t == "subtle" || t == "selection" {
			continue // decoration tones the web stylesheet does not draw
		}
		fmt.Fprintf(&b, "\t--p-%s: light-dark(%s, %s);\n", t, light.Colors[t].Hex, dark.Colors[t].Hex)
	}
	for _, s := range stateNames {
		fmt.Fprintf(&b, "\t--state-%s: var(--p-%s);\n", s, textToken(webStateToken(s)))
	}
	b.WriteString("}\n")
	return b.String(), nil
}

// webStateToken is the palette token the web UI draws a state with: the
// palette's (as the TUI draws it) except done, which is the success green so
// finished work is scannable; the glyph shapes keep done and ready apart.
func webStateToken(s domain.State) string {
	if s == domain.StateDone {
		return "success"
	}
	return palette.StateToken(s)
}

// textToken is the palette token a text color is drawn from. The palette's
// subtle tone is for decoration (2.4:1 on light, 2.9:1 on dark), so text that
// should recede is drawn in muted, which still meets 4.5:1 on both themes.
func textToken(tok string) string {
	if tok == "subtle" {
		return "muted"
	}
	return tok
}

func (s *Server) serveCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	s.cacheHeader(w, r)
	fmt.Fprint(w, s.css)
}

// servePageSheet serves a page-only stylesheet (/_prep/static/<name>.css).
func (s *Server) servePageSheet(w http.ResponseWriter, r *http.Request) {
	name, isCSS := strings.CutSuffix(r.PathValue("file"), ".css")
	css, ok := s.sheets[name]
	if !isCSS || !ok {
		s.notFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	s.cacheHeader(w, r)
	fmt.Fprint(w, css)
}

// staticJS serves the embedded ES modules.
func (s *Server) staticJS() http.Handler {
	sub, _ := fs.Sub(assets, "static/js")
	fileServer := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.cacheHeader(w, r)
		fileServer.ServeHTTP(w, r)
	})
}

// cacheHeader lets a versioned asset URL (?v=<build>) be cached for good
// and everything else be revalidated.
func (s *Server) cacheHeader(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("v") == s.cfg.Build {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
}

// stateNames lists the states in lifecycle order, for the gallery and CSS.
var stateNames = []domain.State{domain.StateOpen, domain.StateDefined, domain.StateReady, domain.StateInProgress, domain.StateDone, domain.StateDropped}
