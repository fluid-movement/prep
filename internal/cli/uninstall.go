package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/projects"
	"github.com/fluid-movement/prep/internal/serve"
	"github.com/fluid-movement/prep/internal/setup"
	"github.com/fluid-movement/prep/internal/userconfig"
)

// executable returns the running binary's path; tests replace it so they
// never delete the test binary.
var executable = os.Executable

// projectsNote ends every uninstall: prep never touches project data.
const projectsNote = "project .prep directories were left untouched; delete them by hand if you no longer want them"

// uninstallStep is what happened to one part of the installation.
type uninstallStep struct {
	Name   string `json:"name"`
	Action string `json:"action"` // done, skipped, failed
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
	Err    string `json:"error,omitempty"`
}

// cmdUninstall removes prep from this machine: it stops the daemon,
// removes the harness integrations, deletes per-user state with --purge
// and deletes the binary last. Every step runs even when an earlier one
// failed. It never reads or writes a project's .prep, so it runs before
// any project lookup.
func cmdUninstall(a *app, args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	purge := fs.Bool("purge", false, "also delete per-user state and configuration")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usageErr("uninstall: unexpected argument %q", pos[0])
	}

	var steps []uninstallStep
	steps = append(steps, uninstallDaemon(a))
	steps = append(steps, uninstallHarnesses(*purge)...)

	stateDir, stateErr := projects.StateDir()
	cfgDir, cfgErr := userconfig.Path()
	if cfgErr == nil {
		cfgDir = filepath.Dir(cfgDir)
	}
	steps = append(steps, purgeStep("state", stateDir, stateErr, *purge), purgeStep("config", cfgDir, cfgErr, *purge))
	steps = append(steps, uninstallBinary())

	failed := 0
	for _, s := range steps {
		if s.Action == "failed" {
			failed++
		}
	}
	if a.json {
		a.emit(map[string]any{"ok": failed == 0, "steps": steps, "note": projectsNote})
	} else {
		for _, s := range steps {
			line := fmt.Sprintf("%-12s %s", s.Name, s.Action)
			if s.Detail != "" {
				line += ": " + s.Detail
			}
			if s.Err != "" {
				line += ": " + s.Err
			}
			a.printf("%s\n", line)
		}
		a.printf("%s\n", projectsNote)
	}
	if failed > 0 {
		return silentErr{&domain.Error{Code: domain.ErrInvalid, Message: fmt.Sprintf("%d uninstall step(s) failed", failed)}}
	}
	return nil
}

func uninstallDaemon(a *app) uninstallStep {
	s := uninstallStep{Name: "daemon"}
	if !serve.Supported {
		s.Action, s.Detail = "skipped", "prep serve is not supported here"
		return s
	}
	dir, err := projects.StateDir()
	if err != nil {
		s.Action, s.Err = "failed", err.Error()
		return s
	}
	stopped, err := (&serve.Controller{Dir: dir, Version: Version, Err: a.errw}).Stop()
	switch {
	case err != nil:
		s.Action, s.Err = "failed", err.Error()
	case stopped:
		s.Action, s.Detail = "done", "stopped prep serve"
	default:
		s.Action, s.Detail = "skipped", "prep serve is not running"
	}
	return s
}

// uninstallHarnesses removes every harness integration, skipping harnesses
// not on this machine and those with nothing installed. Without --purge
// the removed harnesses leave the user config's choices.
func uninstallHarnesses(purge bool) []uninstallStep {
	var steps []uninstallStep
	var gone []string
	for _, h := range setup.All() {
		s := uninstallStep{Name: h.Name()}
		if !h.Detect() {
			s.Action, s.Detail = "skipped", h.Title()+" is not on this machine"
			gone = append(gone, h.Name())
			steps = append(steps, s)
			continue
		}
		removed, err := h.Remove()
		switch {
		case err != nil:
			s.Action, s.Err = "failed", err.Error()
		case removed:
			s.Action, s.Detail = "done", "integration removed"
			gone = append(gone, h.Name())
		default:
			s.Action, s.Detail = "skipped", "no integration installed"
			gone = append(gone, h.Name())
		}
		steps = append(steps, s)
	}
	if purge {
		return steps
	}
	// Forget the removed choices, writing the config only when they change,
	// so a second run does not create one.
	cfg, err := userconfig.Load()
	if err != nil {
		return append(steps, uninstallStep{Name: "config", Action: "failed", Err: err.Error()})
	}
	var keep []string
	for _, n := range cfg.Harnesses {
		if !contains(gone, n) {
			keep = append(keep, n)
		}
	}
	if len(keep) != len(cfg.Harnesses) {
		cfg.Harnesses = keep
		if _, err := userconfig.Save(cfg); err != nil {
			return append(steps, uninstallStep{Name: "config", Action: "failed", Err: err.Error()})
		}
	}
	return steps
}

// purgeStep deletes a per-user directory with --purge and reports it kept
// without. It never follows a symbolic link: a link is removed itself,
// and removing a real directory unlinks the links inside it, so files
// they point to (such as a config kept in a dotfiles repository) stay.
func purgeStep(name, dir string, dirErr error, purge bool) uninstallStep {
	s := uninstallStep{Name: name, Path: dir}
	if dirErr != nil {
		s.Action, s.Err = "failed", dirErr.Error()
		return s
	}
	fi, err := os.Lstat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		s.Action, s.Detail = "skipped", dir+" is not present"
		return s
	case err != nil:
		s.Action, s.Err = "failed", err.Error()
		return s
	case !purge:
		s.Action, s.Detail = "skipped", "kept "+dir+"; --purge deletes it"
		return s
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		err = os.Remove(dir)
	} else {
		err = os.RemoveAll(dir)
	}
	if err != nil {
		s.Action, s.Err = "failed", err.Error()
		return s
	}
	s.Action, s.Detail = "done", "deleted "+dir
	return s
}

// uninstallBinary deletes the running binary, the file a link to it points
// to. A running process may unlink its own file on unix; where the file is
// locked the step fails.
func uninstallBinary() uninstallStep {
	s := uninstallStep{Name: "binary"}
	path, err := executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if errors.Is(err, os.ErrNotExist) {
		s.Action, s.Detail = "skipped", "the binary is already gone"
		return s
	}
	if err != nil {
		s.Action, s.Err = "failed", err.Error()
		return s
	}
	s.Path = path
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.Action, s.Detail = "skipped", path+" is already gone"
			return s
		}
		s.Action, s.Err = "failed", err.Error()
		return s
	}
	s.Action, s.Detail = "done", "deleted "+path
	return s
}
