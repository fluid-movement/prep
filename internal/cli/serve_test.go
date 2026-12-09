//go:build unix

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runServe(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errw strings.Builder
	code = Main(args, strings.NewReader(""), &out, &errw)
	return code, out.String(), errw.String()
}

// serve is dispatched before project resolution: it works in a directory
// that is no prep project, whatever PREP_PROJECT says.
func TestServeCommandsNeedNoProject(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("PREP_PROJECT", "no-such-project")
	t.Setenv("PREP_ROOT", t.TempDir())
	elsewhere := t.TempDir()

	code, out, errOut := runServe(t, "serve", "status", "--json", "--root", elsewhere)
	if code != 0 {
		t.Fatalf("status exit %d: %s %s", code, out, errOut)
	}
	var st map[string]any
	if err := json.Unmarshal([]byte(out), &st); err != nil || st["running"] != false {
		t.Fatalf("status json = %s (%v)", out, err)
	}
	if code, out, _ := runServe(t, "serve", "status", "--root", elsewhere); code != 0 || !strings.Contains(out, "not running") {
		t.Fatalf("status text: %d %q", code, out)
	}
	if code, out, _ := runServe(t, "serve", "stop", "--root", elsewhere); code != 0 || !strings.Contains(out, "not running") {
		t.Fatalf("stop: %d %q", code, out)
	}
	// restart --if-running with no daemon does nothing and starts none.
	if code, out, _ := runServe(t, "serve", "restart", "--if-running", "--json", "--root", elsewhere); code != 0 || !strings.Contains(out, `"restarted": false`) {
		t.Fatalf("restart: %d %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(state, "prep", "serve.json")); err == nil {
		t.Fatal("restart without a daemon wrote serve.json")
	}
	code, out, _ = runServe(t, "serve", "open", "--json", "--root", elsewhere)
	if code != 1 {
		t.Fatalf("open exit %d, want 1: %s", code, out)
	}
	var e struct {
		Error struct{ Code, Next string }
	}
	if err := json.Unmarshal([]byte(out), &e); err != nil || e.Error.Code != "E_NOT_FOUND" || e.Error.Next != "prep serve start" {
		t.Fatalf("open error = %s (%v)", out, err)
	}
}

func TestServeUsageErrors(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, args := range [][]string{
		{"serve", "bogus"},
		{"serve", "start", "--port", "70000"},
		{"serve", "start", "--port", "0"},
		{"serve", "start", "--port", "x"},
		{"serve", "stop", "--port", "9000"},
		{"serve", "status", "extra"},
		{"serve", "restart"},
	} {
		if code, _, _ := runServe(t, args...); code != exitUsage {
			t.Errorf("prep %s: exit %d, want %d", strings.Join(args, " "), code, exitUsage)
		}
	}
}

func TestHelpListsServe(t *testing.T) {
	_, out, _ := runServe(t, "help", "--root", t.TempDir())
	for _, want := range []string{"serve start [--port N]", "stop", "status", "open", "restart --if-running"} {
		if !strings.Contains(out, want) {
			t.Errorf("help does not mention %q", want)
		}
	}
	if strings.Contains(out, "serve run") {
		t.Error("help lists the hidden run subcommand")
	}
}

// Nothing starts a daemon except prep serve: other commands, hooks included,
// leave the state directory without a lock, a serve.json or a log.
func TestNoOtherCommandStartsADaemon(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	h := newHarness(t)
	h.ok("list")
	h.ok("prime")
	h.ok("projects")
	for _, event := range []string{"session-start", "prompt", "finish", "before-tool", "after-tool"} {
		var out, errw strings.Builder
		Main([]string{"hook", event, "--root", h.dir}, strings.NewReader(`{"cwd":"`+h.dir+`","session_id":"s","hook_event_name":"x"}`), &out, &errw)
	}
	for _, args := range [][]string{{"serve", "status"}, {"serve", "stop"}, {"serve", "open"}} {
		runServe(t, args...)
	}
	for _, name := range []string{"serve.json", "serve.log"} {
		if _, err := os.Stat(filepath.Join(state, "prep", name)); err == nil {
			t.Errorf("%s exists: a command started a daemon", name)
		}
	}
	if _, err := os.Stat(filepath.Join(state, "prep", "serve.lock")); err == nil {
		// status, stop and open probe the lock and create the file; what
		// matters is that nobody holds it.
		if code, out, _ := runServe(t, "serve", "status", "--json"); code != 0 || !strings.Contains(out, `"running": false`) {
			t.Errorf("a daemon runs: %s", out)
		}
	}
}
