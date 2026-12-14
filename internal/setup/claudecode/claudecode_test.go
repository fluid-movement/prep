package claudecode

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// fakeClaude mimics the claude plugin commands prep uses, with state.
type fakeClaude struct {
	marketplace string            // source, empty when not added
	installed   string            // version, empty when not installed
	scopes      map[string]bool   // other scopes prep@prep is installed in
	others      map[string]string // other plugins from the marketplace: id to scope
	missing     map[string]bool   // plugins the marketplace no longer has
	calls       []string
	failInstall bool
	failAdd     string // a source marketplace add fails for
}

func (f *fakeClaude) run(args ...string) (string, error) {
	cmd := strings.Join(args, " ")
	f.calls = append(f.calls, cmd)
	switch {
	case cmd == "plugin list --json":
		ps := []map[string]any{}
		if f.installed != "" {
			ps = append(ps, map[string]any{"id": "prep@prep", "version": f.installed, "scope": "user"})
		}
		for scope := range f.scopes {
			ps = append(ps, map[string]any{"id": "prep@prep", "version": "0.1.0", "scope": scope, "projectPath": "/work/app"})
		}
		for id, scope := range f.others {
			ps = append(ps, map[string]any{"id": id, "version": "0.1.0", "scope": scope})
		}
		b, _ := json.Marshal(ps)
		return "warming up\n" + string(b), nil
	case cmd == "plugin marketplace list --json":
		ms := []map[string]any{}
		if f.marketplace != "" {
			repo, ref, _ := strings.Cut(f.marketplace, "#")
			ms = append(ms, map[string]any{"name": "prep", "source": "github", "repo": repo, "ref": ref})
		}
		b, _ := json.Marshal(ms)
		return string(b), nil
	case strings.HasPrefix(cmd, "plugin marketplace add "):
		if src := strings.TrimPrefix(cmd, "plugin marketplace add "); src == f.failAdd {
			return "", fmt.Errorf("no tag in %s", src)
		}
		f.marketplace = strings.TrimPrefix(cmd, "plugin marketplace add ")
		return "✔ Successfully added marketplace: prep", nil
	case cmd == "plugin marketplace remove prep":
		f.marketplace, f.installed, f.others, f.scopes = "", "", nil, nil
		return "removed", nil
	case cmd == "plugin install prep@prep --scope user --json":
		if f.failInstall {
			return `{"outcome":"failed","message":"Plugin not found"}`, nil
		}
		f.installed = strings.TrimPrefix(f.marketplace[strings.LastIndex(f.marketplace, "#")+1:], "v")
		return `{"outcome":"ok","message":"Successfully installed plugin: prep@prep (scope: user)"}`, nil
	case strings.HasPrefix(cmd, "plugin install ") && strings.HasSuffix(cmd, "@prep --scope user --json"):
		id := strings.Fields(cmd)[2]
		if f.missing[id] {
			return `{"outcome":"failed","message":"Plugin not found"}`, nil
		}
		if f.others == nil {
			f.others = map[string]string{}
		}
		f.others[id] = "user"
		return `{"outcome":"ok"}`, nil
	case cmd == "plugin uninstall prep@prep --scope user --json":
		f.installed = ""
		return `{"outcome":"ok"}`, nil
	case strings.HasPrefix(cmd, "plugin uninstall prep@prep --scope "):
		delete(f.scopes, strings.Fields(cmd)[4])
		return `{"outcome":"ok"}`, nil
	}
	return "", nil
}

func TestInstallUpdateRemove(t *testing.T) {
	t.Setenv(SourceEnv, "")
	f := &fakeClaude{}
	h := &Harness{Run: f.run}

	if v, ok, err := h.Installed(); err != nil || ok {
		t.Fatalf("installed before install: %s %v %v", v, ok, err)
	}
	if _, err := h.Install("v0.2.0"); err != nil {
		t.Fatal(err)
	}
	if f.marketplace != "fluid-movement/prep#v0.2.0" {
		t.Fatalf("marketplace pinned to %q", f.marketplace)
	}
	if v, ok, _ := h.Installed(); !ok || v != "v0.2.0" {
		t.Fatalf("installed = %s %v", v, ok)
	}

	// Updating re-pins the marketplace. The plugin listing Installed read
	// serves the update, so only the marketplace listing is read again.
	f.calls = nil
	if _, err := h.Install("v0.3.0"); err != nil {
		t.Fatal(err)
	}
	if f.calls[1] != "plugin marketplace remove prep" || f.marketplace != "fluid-movement/prep#v0.3.0" {
		t.Fatalf("update calls %v, pin %q", f.calls, f.marketplace)
	}

	if removed, err := h.Remove(); err != nil || !removed {
		t.Fatal(removed, err)
	}
	if f.installed != "" || f.marketplace != "" {
		t.Fatalf("after remove: %+v", f)
	}
	if removed, err := h.Remove(); err != nil || removed {
		t.Fatalf("removing twice: %v %v", removed, err)
	}
}

// TestRemoveCoversEveryScopeAndKeepsSiblings checks that Remove uninstalls
// prep@prep from every scope, and keeps the marketplace while another
// plugin from it is installed.
func TestRemoveCoversEveryScopeAndKeepsSiblings(t *testing.T) {
	f := &fakeClaude{marketplace: "fluid-movement/prep#v0.2.0", installed: "0.2.0",
		scopes: map[string]bool{"project": true, "local": true},
		others: map[string]string{"token-ledger@prep": "user", "other@elsewhere": "user"}}
	h := &Harness{Run: f.run}
	if removed, err := h.Remove(); err != nil || !removed {
		t.Fatal(removed, err)
	}
	if f.installed != "" || len(f.scopes) != 0 {
		t.Fatalf("prep left installed: %+v", f)
	}
	if f.marketplace == "" || f.others["token-ledger@prep"] != "user" {
		t.Fatalf("sibling plugin or marketplace removed: %+v %v", f, f.calls)
	}
	// Once the sibling is gone, the marketplace goes too.
	delete(f.others, "token-ledger@prep")
	if removed, err := h.Remove(); err != nil || !removed || f.marketplace != "" {
		t.Fatalf("unused marketplace kept: %v %v %+v", removed, err, f)
	}
}

func TestRemoveKeepsTheMarketplaceWhenAnUninstallFails(t *testing.T) {
	f := &fakeClaude{marketplace: "fluid-movement/prep#v0.2.0", installed: "0.2.0", scopes: map[string]bool{"managed": true}}
	h := &Harness{Run: f.run}
	removed, err := h.Remove()
	if err == nil || !strings.Contains(err.Error(), "managed scope") || !removed {
		t.Fatalf("removed %v err %v", removed, err)
	}
	if f.marketplace == "" || f.installed != "" {
		t.Fatalf("after failed remove: %+v", f)
	}
}

func TestSourceAndFailures(t *testing.T) {
	t.Setenv(SourceEnv, "")
	if _, err := Source("v0.0.0-20261006090120-93aa83c32597"); err == nil || !strings.Contains(err.Error(), SourceEnv) {
		t.Fatalf("development build: %v", err)
	}
	t.Setenv(SourceEnv, "/src/prep")
	if s, _ := Source("dev"); s != "/src/prep" {
		t.Fatalf("override: %q", s)
	}
	f := &fakeClaude{failInstall: true}
	if _, err := (&Harness{Run: f.run}).Install("v1.0.0"); err == nil || err.Error() != "Plugin not found" {
		t.Fatalf("failed install: %v", err)
	}
}

func TestUpdateKeepsOtherPluginsFromTheMarketplace(t *testing.T) {
	t.Setenv(SourceEnv, "")
	f := &fakeClaude{marketplace: "fluid-movement/prep#v0.2.0", installed: "0.2.0",
		others:  map[string]string{"token-ledger@prep": "user", "gone@prep": "user", "local@prep": "project", "other@elsewhere": "user"},
		missing: map[string]bool{"gone@prep": true}}
	warnings, err := (&Harness{Run: f.run}).Install("v0.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if f.others["token-ledger@prep"] != "user" || f.installed != "0.3.0" {
		t.Fatalf("token-ledger not installed again: %+v", f)
	}
	if _, ok := f.others["other@elsewhere"]; ok {
		t.Fatal("a plugin from another marketplace was installed by prep")
	}
	joined := strings.Join(warnings, "\n")
	if len(warnings) != 2 || !strings.Contains(joined, "gone@prep was uninstalled with the marketplace and could not be installed again: Plugin not found") ||
		!strings.Contains(joined, "local@prep (project scope) was uninstalled") {
		t.Fatalf("warnings = %q", warnings)
	}
}

func TestFailedUpdateRestoresTheMarketplace(t *testing.T) {
	t.Setenv(SourceEnv, "")
	f := &fakeClaude{marketplace: "fluid-movement/prep#v0.2.0", installed: "0.2.0", others: map[string]string{"token-ledger@prep": "user"},
		failAdd: "fluid-movement/prep#v0.3.0"}
	_, err := (&Harness{Run: f.run}).Install("v0.3.0")
	if err == nil || !strings.Contains(err.Error(), "kept the previous marketplace fluid-movement/prep#v0.2.0") {
		t.Fatalf("err = %v", err)
	}
	if f.marketplace != "fluid-movement/prep#v0.2.0" || f.installed != "0.2.0" || f.others["token-ledger@prep"] != "user" {
		t.Fatalf("not restored: %+v", f)
	}
}

// TestInstallReusesTheListingInstalledRead checks that the plugin listing
// Installed reads is not read again by the Install that follows it, and that
// no listing runs twice in one status-then-install pass.
func TestInstallReusesTheListingInstalledRead(t *testing.T) {
	t.Setenv(SourceEnv, "")
	f := &fakeClaude{marketplace: "fluid-movement/prep#v0.2.0", installed: "0.2.0",
		others: map[string]string{"token-ledger@prep": "user"}}
	h := &Harness{Run: f.run}
	if _, _, err := h.Installed(); err != nil {
		t.Fatal(err)
	}
	f.calls = nil
	if _, err := h.Install("v0.3.0"); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, c := range f.calls {
		counts[c]++
	}
	for _, c := range []string{"plugin list --json", "plugin marketplace list --json"} {
		if counts[c] > 1 {
			t.Fatalf("%s ran %d times in Install: %v", c, counts[c], f.calls)
		}
	}
	if counts["plugin list --json"] != 0 || counts["plugin marketplace list --json"] != 1 {
		t.Fatalf("install listings: %v", f.calls)
	}
	if f.installed != "0.3.0" || f.others["token-ledger@prep"] != "user" {
		t.Fatalf("install did not use the listing: %+v", f)
	}
	// A listing is used once: the next Install lists the plugins itself.
	f.calls = nil
	if _, err := h.Install("v0.4.0"); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(strings.Join(f.calls, "\n"), "plugin list --json"); n != 1 {
		t.Fatalf("second install listed plugins %d times: %v", n, f.calls)
	}
}
