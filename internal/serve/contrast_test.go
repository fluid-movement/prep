package serve

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The web UI's text tokens must meet WCAG AA (4.5:1) on every background they
// are drawn on, in both themes. The test reads the colors the served
// stylesheet actually declares, so a change to the tokens or to the
// generated primitives is what gets checked.

type rgb [3]float64

const (
	themeLight = 0
	themeDark  = 1
	minText    = 4.5
)

var (
	primRE     = regexp.MustCompile(`(?i)--p-(\w+): light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\);`)
	pageBgRE   = regexp.MustCompile(`(?i)--page-bg: light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\);`)
	subtleRE   = regexp.MustCompile(`--text-subtle: var\(--p-(\w+)\);`)
	fillRE     = regexp.MustCompile(`--([\w-]+): color-mix\(in oklab, var\(--page-bg\), var\(--p-(\w+)\) ([\d.]+)%\);`)
	tintRE     = regexp.MustCompile(`--alert-bg: color-mix\(in oklab, var\(--alert-color\), var\(--page-bg\) ([\d.]+)%\);`)
	stateRE    = regexp.MustCompile(`--state-(\w+): var\(--p-(\w+)\);`)
	themeNames = [2]string{"light", "dark"}
)

func parseHex(t *testing.T, s string) rgb {
	t.Helper()
	n, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		t.Fatalf("bad color %q: %v", s, err)
	}
	return rgb{float64(n >> 16), float64(n >> 8 & 0xff), float64(n & 0xff)}
}

// mix returns p of a over b, the sRGB approximation of color-mix(in oklab).
func mix(a, b rgb, p float64) rgb {
	var out rgb
	for i := range out {
		out[i] = p*a[i] + (1-p)*b[i]
	}
	return out
}

func luminance(c rgb) float64 {
	var l [3]float64
	for i, v := range c {
		v /= 255
		if v <= 0.03928 {
			l[i] = v / 12.92
		} else {
			l[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*l[0] + 0.7152*l[1] + 0.0722*l[2]
}

// contrast is the WCAG 2 contrast ratio of two colors.
func contrast(a, b rgb) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// textTokenSet lists the palette tokens drawn as text: the base text tones,
// the status and accent colors used by badges, notes and alerts, and the
// quiet text role and state colors as the stylesheet declares them.
func textTokenSet(t *testing.T, css string) []string {
	t.Helper()
	set := map[string]bool{"text": true, "muted": true, "accent": true, "success": true, "warning": true, "error": true}
	m := subtleRE.FindStringSubmatch(css)
	if m == nil {
		t.Fatal("tokens do not declare --text-subtle from a palette token")
	}
	set[m[1]] = true
	states := stateRE.FindAllStringSubmatch(css, -1)
	if len(states) == 0 {
		t.Fatal("primitives declare no state colors")
	}
	for _, s := range states {
		set[s[2]] = true
	}
	var out []string
	for tok := range set {
		out = append(out, tok)
	}
	return out
}

// knownBelow are the light-theme pairs of a chromatic palette token on the
// darker fills that fall short of 4.5:1: the palette's accent, success and
// warning are tuned for the page and the 5% fill, and are shared with the
// TUI. Chromatic words (state, blocked, accent) must not be drawn on the
// hover, selected or flash backgrounds in the light theme until the palette
// is darkened; the test fails if a pair starts to pass, so the list shrinks.
var knownBelow = map[string]bool{
	"light accent on fill-hover":   true,
	"light accent on fill-active":  true,
	"light accent on flash":        true,
	"light success on fill-active": true,
	"light success on flash":       true,
	"light warning on fill-active": true,
	"light warning on flash":       true,
}

func TestTextTokensMeetContrastOnTheirBackgrounds(t *testing.T) {
	s, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	css := s.css

	palette := map[string][2]rgb{}
	for _, m := range primRE.FindAllStringSubmatch(css, -1) {
		palette[m[1]] = [2]rgb{parseHex(t, m[2]), parseHex(t, m[3])}
	}
	// The alert tint is the text color over the page: 100% minus the page's share.
	tm := tintRE.FindStringSubmatch(css)
	if tm == nil {
		t.Fatal("tokens do not declare --alert-bg")
	}
	page100, _ := strconv.ParseFloat(tm[1], 64)
	tint := 1 - page100/100
	// The fills are a palette token mixed over the page by a share, as the
	// stylesheet declares them; the flash is the accent over the page.
	fills := map[string]struct {
		tok   string
		share float64
	}{}
	for _, m := range fillRE.FindAllStringSubmatch(css, -1) {
		share, _ := strconv.ParseFloat(m[3], 64)
		fills[m[1]] = struct {
			tok   string
			share float64
		}{m[2], share / 100}
	}
	backgrounds := []string{"fill", "fill-hover", "fill-active", "flash"}
	for _, name := range backgrounds {
		if _, ok := fills[name]; !ok {
			t.Fatalf("tokens do not declare --%s as a mix over the page", name)
		}
	}
	pm := pageBgRE.FindStringSubmatch(css)
	if pm == nil {
		t.Fatal("tokens do not declare --page-bg for both themes")
	}
	page := [2]rgb{parseHex(t, pm[1]), parseHex(t, pm[2])}

	for _, tok := range textTokenSet(t, css) {
		colors, ok := palette[tok]
		if !ok {
			t.Fatalf("text token %s is not a generated primitive", tok)
		}
		for th := range 2 {
			bg := page[th]
			text := colors[th]
			// The backgrounds a text token is drawn on: the page, the fills
			// (rail, hover, the selected row), the changed-row flash, and the
			// tint behind an alert or notice of the same color.
			tints := map[string]rgb{
				"page":       bg,
				"alert tint": mix(text, bg, tint),
			}
			for _, name := range backgrounds {
				f := fills[name]
				tints[name] = mix(palette[f.tok][th], bg, f.share)
			}
			for name, b := range tints {
				got := contrast(text, b)
				key := themeNames[th] + " " + tok + " on " + name
				switch {
				case got < minText && !knownBelow[key]:
					t.Errorf("%s text %s on %s is %.2f:1, below %.1f:1", themeNames[th], tok, name, got, minText)
				case got >= minText && knownBelow[key]:
					t.Errorf("%s now meets %.1f:1 (%.2f:1): remove it from knownBelow", key, minText, got)
				}
			}
		}
	}
}

// TestTextTokensAreNotDecorationTones checks the mapping itself, so a
// stylesheet that draws text from the palette's subtle tone fails by name too.
func TestTextTokensAreNotDecorationTones(t *testing.T) {
	s, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range textTokenSet(t, s.css) {
		if tok == "subtle" {
			t.Errorf("subtle is a decoration tone and cannot draw text")
		}
	}
	if !strings.Contains(s.css, "--text-subtle: var(--p-muted);") {
		t.Error("quiet text is not drawn from muted")
	}
}

// TestGalleryShowsEveryTextTokenOnItsBackgrounds checks the gallery's swatches
// of each text token, in both themes, on the page, fill, hover, active, flash and tint.
func TestGalleryShowsEveryTextTokenOnItsBackgrounds(t *testing.T) {
	_, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	for _, tok := range []string{"text", "muted", "subtle", "accent", "success", "warning", "danger"} {
		if !strings.Contains(body, `data-token="`+tok+`"`) {
			t.Errorf("the gallery lacks the %s text token", tok)
		}
	}
	for _, cls := range []string{"swatch-page", "swatch-fill", "swatch-hover", "swatch-active", "swatch-flash", "swatch-tint"} {
		if strings.Count(body, cls) < 2*7 {
			t.Errorf("the gallery shows %s for fewer than every token in both themes", cls)
		}
	}
}

// TestNoBoldWeight: the scale is 400, 500 and 600; 700 is dropped.
func TestNoBoldWeight(t *testing.T) {
	literal := regexp.MustCompile(`font-weight:\s*(700|800|900|bold|bolder)\b`)
	for _, f := range allCSS(t) {
		if strings.Contains(f.Src, "--weight-bold") {
			t.Errorf("%s uses --weight-bold, which is dropped", f.Name)
		}
		if literal.MatchString(f.Src) {
			t.Errorf("%s sets a bold font weight", f.Name)
		}
	}
	s, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.css, "--weight-bold") {
		t.Error("the served stylesheet declares --weight-bold")
	}
}
