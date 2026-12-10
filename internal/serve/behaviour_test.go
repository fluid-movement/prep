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
		`"aria-current"`, `showModal`, `createElement("dialog")`, `[data-c="filter"] input[type="search"]`, `import {`, "[", "]",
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
		"sessionStorage", "JSON.parse", "} catch {", "RowChanges", "setInterval", "60000", `"pageshow"`,
		"data-live-dot", "reconnecting", "data-changed", "2000", "beforeNodeMorphed", `"datetime"`,
	} {
		if !strings.Contains(live, want) {
			t.Errorf("prep-live.js lacks %s", want)
		}
	}
	// A morph of <main> into the incoming <main> must be outerHTML: with
	// innerHTML idiomorph takes the incoming <main> as a child of the old one
	// and nests a second frame, doubling the page gutter after the first view.
	if !strings.Contains(live, `morphStyle: "outerHTML"`) || strings.Contains(live, `morphStyle: "innerHTML"`) {
		t.Error("prep-live.js must morph <main> with morphStyle outerHTML")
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
	for _, want := range []string{"[data-live-dot]", "[data-changed]", "1.6s", ".copy-live"} {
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
	for _, f := range []string{"prep.js", "prep-keys.js", "prep-live.js", "prep-copy.js", "prep-time.js", "prep-rows.js"} {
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
	pid := regexp.MustCompile(`<tr id="p-[^"]+">`)
	if !pid.MatchString(get(h, "/").Body.String()) {
		t.Error("overview project rows lack p-<key> ids")
	}
	p := "/p/" + fixtureID + "/"
	if !strings.Contains(get(h, p).Body.String(), `id="`+ids["alpha"]+`"`) {
		t.Error("issue rows lack their ID as id")
	}
	kh, _, _ := knowledgeServer(t)
	body := get(kh, p+"k/").Body.String()
	k := regexp.MustCompile(`<li class="entry" data-c="entry" id="(k-[0-9a-f]{12})"`)
	found := k.FindAllStringSubmatch(body, -1)
	if len(found) == 0 {
		t.Fatal("no knowledge entry carries a k-<hash> id")
	}
	seen := map[string]bool{}
	for _, m := range found {
		if seen[m[1]] {
			t.Errorf("duplicate knowledge row id %s", m[1])
		}
		seen[m[1]] = true
	}
}

// TestRowSelectorShared checks that keys and live take the rows from the one
// selector, and that the markup of the issue and knowledge lists matches it.
func TestRowSelectorShared(t *testing.T) {
	rows := jsSource(t, "prep-rows.js")
	if !strings.Contains(rows, `export const rowSelector = '[data-c="row"][id], [data-c="entry"][id]'`) {
		t.Fatal("prep-rows.js lacks the shared row selector")
	}
	for _, f := range []string{"prep-keys.js", "prep-live.js"} {
		src := jsSource(t, f)
		if !strings.Contains(src, `from "./prep-rows.js"`) {
			t.Errorf("%s does not import the shared row module", f)
		}
		if strings.Contains(src, `[data-c="row"]`) || strings.Contains(src, `[data-c="entry"]`) {
			t.Errorf("%s has its own row selector", f)
		}
	}
	h, _ := fixtureServer(t)
	p := "/p/" + fixtureID + "/"
	if body := get(h, p).Body.String(); !regexp.MustCompile(`<li class="row" id="[^"]+" data-c="row"`).MatchString(body) {
		t.Error("issue list rows do not match the shared selector")
	}
	if body := get(h, p+"k/").Body.String(); strings.Contains(body, `class="entry"`) &&
		!regexp.MustCompile(`<li class="entry" data-c="entry" id="k-[0-9a-f]+"`).MatchString(body) {
		t.Error("knowledge entries do not match the shared selector")
	}
	if body := get(h, "/_prep/gallery").Body.String(); !regexp.MustCompile(`<li class="entry" data-c="entry" id="k-[\w-]+"`).MatchString(body) {
		t.Error("gallery entries do not match the shared selector")
	}
	layout := string(mustAsset(t, "templates/layout.html"))
	if !strings.Contains(layout, `class="keys-hint" data-keys-help`) {
		t.Error("the header lacks the ? hint button")
	}
}

// TestKeyboardBehaviour drives the scripts in node with a small fake DOM:
// the shared selector, arrows only on a page with rows, c without a
// selection, g followed by another key, ? toggling, / and [ ].
func TestKeyboardBehaviour(t *testing.T) { runNode(t, "keys.mjs", keysScript) }

// TestLiveChangesAndTime checks the first live change is flagged (two
// morphs) and the short relative times.
func TestLiveChangesAndTime(t *testing.T) { runNode(t, "rows.mjs", rowsScript) }

func runNode(t *testing.T, name, script string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	for _, f := range []string{"prep-keys.js", "prep-rows.js", "prep-time.js"} {
		if err := os.WriteFile(dir+"/"+strings.TrimSuffix(f, ".js")+".mjs", []byte(strings.ReplaceAll(jsSource(t, f), `"./prep-rows.js"`, `"./prep-rows.mjs"`)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(dir+"/"+name, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, dir+"/"+name)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TZ=UTC", "HOME="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

const keysScript = `
import assert from "node:assert/strict";
class Element {
	constructor(id = "", attrs = {}) { this.id = id; this.attrs = { ...attrs }; this.kids = {}; this.visible = true; }
	checkVisibility() { return this.visible; }
	setAttribute(k, v) { this.attrs[k] = v; }
	removeAttribute(k) { delete this.attrs[k]; }
	matches() { return true; }
	closest() { return null; }
	querySelector(sel) { return this.kids[sel] ?? null; }
	scrollIntoView() {}
}
const listeners = {};
const store = new Map();
let rows = [], inputs = [], rail = null, main = null;
globalThis.Element = Element;
globalThis.sessionStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, v) };
globalThis.location = { pathname: "/p/x/", href: "http://h/p/x/", assigned: [], assign(u) { this.assigned.push(u); } };
globalThis.document = {
	addEventListener: (type, fn) => (listeners[type] = fn),
	querySelectorAll: (sel) => (sel.includes("input") ? inputs : sel.includes("aria-current") ? rows.filter((r) => r.attrs["aria-current"]) : rows),
	querySelector: (sel) => (sel === '[data-c="rail"]' ? rail : sel === "main prep-copy" ? main : null),
	getElementById: (id) => rows.find((r) => r.id === id) ?? null,
};
const keys = await import("./prep-keys.mjs");
const key = (k, target = new Element()) => {
	const event = { key: k, target, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; } };
	listeners.keydown(event);
	return event;
};
const link = (path) => ({ href: "http://h" + path });
const copier = () => ({ copies: 0, copy() { this.copies++; } });
const mk = (id, path, copy) => {
	const r = new Element(id);
	r.kids[".row-title, .entry-title"] = link(path);
	if (copy) r.kids["prep-copy"] = copy;
	return r;
};

// A knowledge-style page: entries without a copy element, one hidden row.
rows = [mk("k-a", "/p/x/k/a"), mk("k-b", "/p/x/k/b"), mk("k-c", "/p/x/k/c")];
rows[1].visible = false;
assert.equal(key("ArrowDown").defaultPrevented, true);
assert.equal(rows[0].attrs["aria-current"], "true");
key("j");
assert.equal(rows[2].attrs["aria-current"], "true", "hidden rows are skipped");
assert.equal(rows[0].attrs["aria-current"], undefined);
key("k");
assert.equal(rows[0].attrs["aria-current"], "true");

// c with no selection on a page with rows copies nothing.
rows = [mk("a", "/p/x/i/a", copier()), mk("b", "/p/x/i/b", copier())];
main = copier();
keys.onKey; // exported
key("c");
assert.equal(main.copies, 0, "c without a selection must not copy on a list page");
assert.equal(rows[0].kids["prep-copy"].copies, 0);
key("j");
key("c");
assert.equal(rows[0].kids["prep-copy"].copies, 1);

// A page without rows keeps its arrows and copies its own ID.
const keep = rows;
rows = [];
assert.equal(key("ArrowDown").defaultPrevented, false);
assert.equal(key("ArrowUp").defaultPrevented, false);
key("c");
assert.equal(main.copies, 1);
// A detail page (rail) has no rows even when linked records carry ids.
rows = keep;
rail = new Element();
assert.equal(key("ArrowDown").defaultPrevented, false);
rail = null;
rows = keep;

// g then a key that is not a chord key lets that key through.
let e = key("g");
assert.equal(e.defaultPrevented, false);
e = key("j");
assert.equal(e.defaultPrevented, true, "g j moves");
key("g");
e = key("i");
assert.equal(e.defaultPrevented, true);
assert.deepEqual(location.assigned.at(-1), "/p/x/");

// / focuses the visible search input, not the hidden ones.
const search = Object.assign(new Element(), { focused: false, focus() { this.focused = true; }, select() {} });
inputs = [Object.assign(new Element(), { visible: false }), search];
e = key("/");
assert.equal(e.defaultPrevented, true);
assert.equal(search.focused, true);
inputs = [];
assert.equal(key("/").defaultPrevented, false, "no filter, / is not taken");

// [ and ] go to the neighbours of the list the page was opened from.
globalThis.document.querySelector = () => null;
const { saveList, loadList } = await import("./prep-rows.mjs");
saveList(keep);
assert.deepEqual(loadList(), ["/p/x/i/a", "/p/x/i/b"]);
location.pathname = "/p/x/i/a";
location.assigned.length = 0;
key("]");
assert.deepEqual(location.assigned, ["/p/x/i/b"]);
key("[");
assert.equal(location.assigned.length, 1, "no previous item before the first");
location.pathname = "/p/x/i/zzz";
key("]");
assert.equal(location.assigned.length, 1, "a page outside the list does nothing");

// ? opens and closes the help.
globalThis.document.createElement = (tag) => {
	const el = new Element();
	el.tag = tag; el.append = () => {}; el.addEventListener = () => {};
	el.showModal = () => { el.open = true; };
	el.close = () => { el.open = false; };
	return el;
};
globalThis.document.body = { append() {} };
const dialogs = [];
const create = globalThis.document.createElement;
globalThis.document.createElement = (tag) => { const el = create(tag); if (tag === "dialog") dialogs.push(el); return el; };
key("?");
assert.equal(dialogs[0].open, true);
assert.equal(key("?").defaultPrevented, true);
assert.equal(dialogs[0].open, false);
console.log("ok");
`

const rowsScript = `
import assert from "node:assert/strict";
import { RowChanges, neighbour } from "./prep-rows.mjs";
import { relativeText } from "./prep-time.mjs";

// Two morphs: the first live change after load is flagged, the second too,
// and an unchanged one is not.
const changes = new RowChanges(new Map([["a", "A1"], ["b", "B1"]]));
assert.deepEqual(changes.update(new Map([["a", "A1"], ["b", "B2"]])), ["b"], "first morph");
assert.deepEqual(changes.update(new Map([["a", "A1"], ["b", "B2"]])), [], "nothing changed");
assert.deepEqual(changes.update(new Map([["a", "A2"], ["b", "B2"], ["c", "C1"]])), ["a", "c"], "second morph");

assert.equal(neighbour(["x", "y", "z"], "y", 1), "z");
assert.equal(neighbour(["x", "y", "z"], "y", -1), "x");
assert.equal(neighbour(["x", "y", "z"], "z", 1), "");
assert.equal(neighbour(["x"], "q", 1), "");

const now = Date.parse("2026-12-09T12:00:00Z");
const ago = (s) => now - s * 1000;
assert.equal(relativeText(ago(5), now), "now");
assert.equal(relativeText(ago(5 * 60), now), "5m");
assert.equal(relativeText(ago(3 * 3600 + 20), now), "3h");
assert.equal(relativeText(ago(2 * 86400), now), "2d");
assert.equal(relativeText(ago(6.5 * 86400), now), "6d");
assert.equal(relativeText(Date.parse("2026-12-01T12:00:00Z"), now), "Dec 1");
assert.equal(relativeText(Date.parse("2026-03-04T12:00:00Z"), now), "Mar 4");
assert.equal(relativeText(Date.parse("2025-12-09T12:00:00Z"), now), "Dec 9, 2025");
console.log("ok");
`
