package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/fluid-movement/prep/internal/setup"
)

// uninstallFixture replaces the real harnesses with fakes, points the state
// and config directories at temporary ones and the binary at a temporary
// file, so uninstall never touches the test binary or real state.
type uninstallFixture struct {
	h                *harness
	state, cfg, bin  string
	alpha, beta, gam *fakeHarness
	log              []string
}

func newUninstallFixture(t *testing.T) *uninstallFixture {
	f := &uninstallFixture{h: newHarness(t)}
	base := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(base, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "config"))
	f.state = filepath.Join(base, "state", "prep")
	f.cfg = filepath.Join(base, "config", "prep")
	f.bin = filepath.Join(base, "bin", "prep")
	if err := os.MkdirAll(filepath.Dir(f.bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.bin, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The binary is reached through a link, as installs often do.
	link := filepath.Join(base, "bin", "prep-link")
	if err := os.Symlink(f.bin, link); err != nil {
		t.Fatal(err)
	}
	old := executable
	executable = func() (string, error) { return link, nil }
	t.Cleanup(func() { executable = old })

	for _, name := range []string{"claude-code", "codex"} {
		if h, ok := setup.Get(name); ok {
			setup.Unregister(name)
			t.Cleanup(func() { setup.Register(h) })
		}
	}
	f.alpha = &fakeHarness{name: "alpha", detected: true, version: "v1.0.0", log: &f.log}
	f.beta = &fakeHarness{name: "beta", detected: false, log: &f.log}
	f.gam = &fakeHarness{name: "gamma", detected: true, log: &f.log}
	for _, fh := range []*fakeHarness{f.alpha, f.beta, f.gam} {
		setup.Register(fh)
		name := fh.name
		t.Cleanup(func() { setup.Unregister(name) })
	}
	return f
}

type uninstallOut struct {
	OK    bool            `json:"ok"`
	Steps []uninstallStep `json:"steps"`
	Note  string          `json:"note"`
}

func (f *uninstallFixture) run(args ...string) (int, uninstallOut) {
	f.h.t.Helper()
	code, out := f.h.run(append([]string{"uninstall", "--json"}, args...)...)
	var r uninstallOut
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		f.h.t.Fatalf("bad json: %v\n%s", err, out)
	}
	return code, r
}

func actions(r uninstallOut) string {
	var parts []string
	for _, s := range r.Steps {
		parts = append(parts, s.Name+"="+s.Action)
	}
	return strings.Join(parts, " ")
}

// snapshot lists a directory tree with file contents, to show it unchanged.
func snapshot(t *testing.T, dir string) string {
	var lines []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		line := p
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			line += " " + string(b)
		}
		lines = append(lines, line)
		return nil
	})
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func TestUninstallKeepsStateWithoutPurgeAndLeavesProjectsAlone(t *testing.T) {
	f := newUninstallFixture(t)
	if err := os.MkdirAll(f.state, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(f.state, "projects.json"), []byte(`{"projects":[]}`), 0o644)
	if err := os.MkdirAll(f.cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(f.cfg, "config.yaml"), []byte("harnesses:\n  - alpha\n  - beta\n"), 0o644)
	before := snapshot(t, filepath.Join(f.h.dir, ".prep"))

	code, r := f.run()
	if code != 0 || !r.OK {
		t.Fatalf("exit %d: %+v", code, r)
	}
	if got := actions(r); got != "daemon=skipped alpha=done beta=skipped gamma=skipped state=skipped config=skipped binary=done" {
		t.Fatalf("steps: %s", got)
	}
	if strings.Join(f.log, ",") != "alpha remove,gamma remove" {
		t.Fatalf("undetected harness touched: %v", f.log)
	}
	if _, err := os.Stat(f.bin); !os.IsNotExist(err) {
		t.Fatalf("binary not deleted: %v", err)
	}
	if want, _ := filepath.EvalSymlinks(filepath.Dir(f.bin)); r.Steps[len(r.Steps)-1].Path != filepath.Join(want, "prep") {
		t.Fatalf("binary path %q, want the link's target %q", r.Steps[len(r.Steps)-1].Path, f.bin)
	}
	if _, err := os.Stat(filepath.Join(f.state, "projects.json")); err != nil {
		t.Fatalf("state deleted without --purge: %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(f.cfg, "config.yaml"))
	if strings.Contains(string(b), "alpha") || strings.Contains(string(b), "beta") {
		t.Fatalf("removed harnesses still chosen:\n%s", b)
	}
	if !strings.Contains(r.Note, "project .prep directories were left untouched") {
		t.Fatalf("note: %q", r.Note)
	}
	if after := snapshot(t, filepath.Join(f.h.dir, ".prep")); after != before {
		t.Fatalf("project .prep changed:\nbefore\n%s\nafter\n%s", before, after)
	}

	// A second run is a no-op that succeeds.
	code, r = f.run()
	if code != 0 || actions(r) != "daemon=skipped alpha=skipped beta=skipped gamma=skipped state=skipped config=skipped binary=skipped" {
		t.Fatalf("second run exit %d: %s", code, actions(r))
	}

	// Text output says each step and ends with the note.
	_, out := f.h.run("uninstall")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.HasPrefix(lines[0], "daemon       skipped") || lines[len(lines)-1] != projectsNote {
		t.Fatalf("text:\n%s", out)
	}
}

func TestUninstallPurgeKeepsSymlinkTargets(t *testing.T) {
	f := newUninstallFixture(t)
	if err := os.MkdirAll(f.state, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"projects.json", "serve.json", "serve.log"} {
		os.WriteFile(filepath.Join(f.state, n), []byte("x"), 0o644)
	}
	// The config file is a link into a dotfiles repository, and the state
	// directory holds a link to a directory: neither target may go.
	dotfiles := t.TempDir()
	target := filepath.Join(dotfiles, "config.yaml")
	os.WriteFile(target, []byte("harnesses:\n  - alpha\n"), 0o644)
	os.MkdirAll(filepath.Join(dotfiles, "keep"), 0o755)
	os.WriteFile(filepath.Join(dotfiles, "keep", "file"), []byte("keep"), 0o644)
	if err := os.MkdirAll(f.cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(f.cfg, "config.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dotfiles, "keep"), filepath.Join(f.state, "linked")); err != nil {
		t.Fatal(err)
	}

	code, r := f.run("--purge")
	if code != 0 || actions(r) != "daemon=skipped alpha=done beta=skipped gamma=skipped state=done config=done binary=done" {
		t.Fatalf("exit %d: %s", code, actions(r))
	}
	for _, d := range []string{f.state, f.cfg} {
		if _, err := os.Lstat(d); !os.IsNotExist(err) {
			t.Fatalf("%s not deleted: %v", d, err)
		}
	}
	if b, err := os.ReadFile(target); err != nil || !strings.Contains(string(b), "alpha") {
		t.Fatalf("symlink target touched: %v %q", err, b)
	}
	if _, err := os.Stat(filepath.Join(dotfiles, "keep", "file")); err != nil {
		t.Fatalf("linked directory's contents deleted: %v", err)
	}

	// A config directory that is itself a link is unlinked, not emptied.
	os.Remove(f.cfg)
	if err := os.Symlink(dotfiles, f.cfg); err != nil {
		t.Fatal(err)
	}
	if code, r := f.run("--purge"); code != 0 || r.Steps[len(r.Steps)-2].Action != "done" {
		t.Fatalf("exit %d: %s", code, actions(r))
	}
	if _, err := os.Lstat(f.cfg); !os.IsNotExist(err) {
		t.Fatalf("link left: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("linked directory emptied: %v", err)
	}
}

func TestUninstallFailedStepDoesNotStopLaterOnes(t *testing.T) {
	f := newUninstallFixture(t)
	f.alpha.failRemove = "claude broke"
	code, r := f.run()
	if code == 0 || r.OK {
		t.Fatalf("exit %d ok %v", code, r.OK)
	}
	if got := actions(r); got != "daemon=skipped alpha=failed beta=skipped gamma=skipped state=skipped config=skipped binary=done" {
		t.Fatalf("steps: %s", got)
	}
	if r.Steps[1].Err != "claude broke" {
		t.Fatalf("error: %+v", r.Steps[1])
	}
	if _, err := os.Stat(f.bin); !os.IsNotExist(err) {
		t.Fatal("binary kept after a failed step")
	}
	if code, _ := f.h.run("uninstall", "extra"); code != exitUsage {
		t.Fatalf("unexpected argument: exit %d", code)
	}
}
