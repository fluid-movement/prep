package serve

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func jsSource(t *testing.T, name string) string {
	t.Helper()
	b, err := assets.ReadFile("static/js/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestKeyboardSource(t *testing.T) {
	keys := jsSource(t, "prep-keys.js")
	for _, want := range []string{
		`case "j"`, `case "k"`, `case "ArrowDown"`, `case "ArrowUp"`, `case "Enter"`, `case "/"`, `case "c"`, `case "g"`, `case "?"`,
		`"aria-current"`, `showModal`, `createElement("dialog")`, `[data-c="filter"] input`,
		"/^[pik]$/", `"k/"`, "typing(event.target)", "ctrlKey", "metaKey", "prep:morphed",
	} {
		if !strings.Contains(keys, want) {
			t.Errorf("prep-keys.js lacks %s", want)
		}
	}
	if !strings.Contains(keys, `input, textarea, select, [contenteditable]`) {
		t.Error("keys are not ignored while typing")
	}
	if !strings.Contains(jsSource(t, "prep.js"), "prep-keys.js") {
		t.Error("the entry module does not load the keyboard")
	}
	css := string(mustAsset(t, "static/css/components/keyboard.css"))
	if !strings.Contains(css, `[aria-current="true"]`) || !strings.Contains(css, ".keys-help") {
		t.Error("keyboard.css lacks the selection or the help dialog")
	}
}

func mustAsset(t *testing.T, name string) []byte {
	t.Helper()
	b, err := assets.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestLiveSource(t *testing.T) {
	live := jsSource(t, "prep-live.js")
	for _, want := range []string{
		"sessionStorage", "JSON.parse", "} catch {", "setInterval", "60000", `"pageshow"`,
		"data-live-dot", "reconnecting", "data-changed", "2000", "beforeNodeMorphed", `"datetime"`,
	} {
		if !strings.Contains(live, want) {
			t.Errorf("prep-live.js lacks %s", want)
		}
	}
	if n := strings.Count(live, "location.reload()"); n != 1 {
		t.Errorf("prep-live.js reloads in %d places, want the one guarded #reload", n)
	}
	copyjs := jsSource(t, "prep-copy.js")
	for _, want := range []string{`"aria-live", "polite"`, "Copy ID of ", "Press Cmd+C or Ctrl+C"} {
		if !strings.Contains(copyjs, want) {
			t.Errorf("prep-copy.js lacks %s", want)
		}
	}
	if strings.Contains(copyjs, "copy-status") {
		t.Error("copy feedback is not through the one live region")
	}
	live2 := string(mustAsset(t, "static/css/components/live.css"))
	for _, want := range []string{"[data-live-dot]", "[data-changed]", "2s", ".copy-live"} {
		if !strings.Contains(live2, want) {
			t.Errorf("live.css lacks %s", want)
		}
	}
}

func TestJSParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	for _, f := range []string{"prep.js", "prep-keys.js", "prep-live.js", "prep-copy.js", "prep-time.js"} {
		src := t.TempDir() + "/" + strings.TrimSuffix(f, ".js") + ".mjs"
		if err := os.WriteFile(src, []byte(jsSource(t, f)), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(node, "--check", src).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", f, err, out)
		}
	}
}

func TestStableIDs(t *testing.T) {
	h, ids := fixtureServer(t)
	pid := regexp.MustCompile(`<article class="card" id="p-[^"]+" data-c="card"`)
	if !pid.MatchString(get(h, "/").Body.String()) {
		t.Error("overview cards lack p-<key> ids")
	}
	p := "/p/" + fixtureID + "/"
	if !strings.Contains(get(h, p).Body.String(), `id="`+ids["alpha"]+`"`) {
		t.Error("issue rows lack their ID as id")
	}
	body := get(h, p+"k/").Body.String()
	k := regexp.MustCompile(`<li class="row" id="(k-[0-9a-f]{12})"`)
	found := k.FindAllStringSubmatch(body, -1)
	if len(found) == 0 {
		// The fixture has no knowledge entries; the gallery shows some.
		found = k.FindAllStringSubmatch(get(h, "/_prep/gallery").Body.String(), -1)
		if len(found) == 0 {
			t.Fatal("no knowledge row carries a k-<hash> id")
		}
	}
	seen := map[string]bool{}
	for _, m := range found {
		if seen[m[1]] {
			t.Errorf("duplicate knowledge row id %s", m[1])
		}
		seen[m[1]] = true
	}
}
