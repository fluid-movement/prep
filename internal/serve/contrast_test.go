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
	tintRE     = regexp.MustCompile(`--tint-strength: (\d+)%;`)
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
	tm := tintRE.FindStringSubmatch(css)
	if tm == nil {
		t.Fatal("tokens do not declare --tint-strength")
	}
	tint, _ := strconv.ParseFloat(tm[1], 64)
	tint /= 100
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
			// The backgrounds a text token is drawn on: the page, the raised
			// surface (5% text over the page), the row hover (55% selection
			// over the page), and the tint behind a badge or an alert
			// or notice (--tint-strength) of the same color.
			raised := mix(palette["text"][th], bg, 0.05)
			hover := mix(palette["selection"][th], bg, 0.55)
			tints := map[string]rgb{
				"page":       bg,
				"raised":     raised,
				"row hover":  hover,
				"badge tint": mix(text, bg, tint),
				"alert tint": mix(text, bg, tint),
			}
			for name, b := range tints {
				if got := contrast(text, b); got < minText {
					t.Errorf("%s text %s on %s is %.2f:1, below %.1f:1", themeNames[th], tok, name, got, minText)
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
// of each text token, in both themes, on the page, raised, hover and tint.
func TestGalleryShowsEveryTextTokenOnItsBackgrounds(t *testing.T) {
	_, h := newServer(t)
	body := get(h, "/_prep/gallery").Body.String()
	for _, tok := range []string{"text", "muted", "subtle", "accent", "success", "warning", "danger"} {
		if !strings.Contains(body, `data-token="`+tok+`"`) {
			t.Errorf("the gallery lacks the %s text token", tok)
		}
	}
	for _, cls := range []string{"swatch-page", "swatch-raised", "swatch-hover", "swatch-tint"} {
		if strings.Count(body, cls) < 2*7 {
			t.Errorf("the gallery shows %s for fewer than every token in both themes", cls)
		}
	}
}
