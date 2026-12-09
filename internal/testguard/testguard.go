// Package testguard lets test binaries of packages that touch the user's
// home, state or configuration refuse to run against the real ones.
package testguard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Vars are the environment variables that locate the user's files.
var Vars = []string{"HOME", "XDG_STATE_HOME", "XDG_CONFIG_HOME"}

// Check returns an error naming each of Vars that is unset or does not point
// into a temporary directory (after resolving symlinks).
func Check() error {
	var roots []string
	for _, r := range []string{os.TempDir(), "/tmp"} {
		if p, err := filepath.EvalSymlinks(r); err == nil {
			roots = append(roots, p)
		}
	}
	var bad []string
	for _, v := range Vars {
		val := os.Getenv(v)
		if val == "" {
			bad = append(bad, v+" is unset")
			continue
		}
		p := resolve(val)
		ok := false
		for _, r := range roots {
			if p != r && strings.HasPrefix(p, r+string(filepath.Separator)) {
				ok = true
			}
		}
		if !ok {
			bad = append(bad, v+"="+val+" is not in a temporary directory")
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("refusing to run: tests must not touch the real home, state or config; set %s to temp dirs (%s)",
			strings.Join(Vars, ", "), strings.Join(bad, "; "))
	}
	return nil
}

// Main is a TestMain body: it exits with status 2 when Check fails and
// otherwise returns so the caller runs the tests.
func Main() {
	if err := Check(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

// resolve evaluates symlinks in the longest existing prefix of path, so a
// directory that does not exist yet still resolves like its parent.
func resolve(path string) string {
	path = filepath.Clean(path)
	rest := ""
	for {
		if p, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(p, rest)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(path, rest)
		}
		rest = filepath.Join(filepath.Base(path), rest)
		path = parent
	}
}
