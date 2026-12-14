// Package claudecode integrates prep with Claude Code: it installs the prep
// plugin, served from the prep repository as its own marketplace, at user
// scope through Claude Code's plugin commands.
package claudecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fluid-movement/prep/internal/setup"
	"github.com/fluid-movement/prep/internal/update"
)

const (
	marketplace = "prep"
	pluginID    = "prep@prep"
	// SourceEnv names a marketplace source to use instead of the release
	// tag, such as a prep checkout for development builds.
	SourceEnv = "PREP_PLUGIN_SOURCE"
)

func init() { setup.Register(&Harness{}) }

// Harness is the Claude Code integration.
type Harness struct {
	// Run executes the claude CLI; nil runs the real one. Tests replace it.
	Run func(args ...string) (string, error)

	// listed is the plugin listing Installed read last. Install uses it
	// instead of listing the plugins again, and clears it; nil means Install
	// lists them itself.
	listed *[]plugin
}

func (h *Harness) Name() string  { return "claude-code" }
func (h *Harness) Title() string { return "Claude Code" }

func (h *Harness) Detect() bool {
	if h.Run != nil {
		return true
	}
	_, err := exec.LookPath("claude")
	return err == nil
}

func (h *Harness) run(args ...string) (string, error) {
	return h.runIn("", args...)
}

// runIn runs the claude CLI in dir ("" for the current directory), which
// project and local scope commands act on.
func (h *Harness) runIn(dir string, args ...string) (string, error) {
	if h.Run != nil {
		return h.Run(args...)
	}
	cmd := exec.Command("claude", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("claude %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(lastLine(string(out))))
	}
	return string(out), nil
}

type plugin struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Scope   string `json:"scope"`
	// ProjectPath is the project a project or local scope install belongs
	// to, when the listing says.
	ProjectPath string `json:"projectPath"`
}

// plugins reads claude plugin list.
func (h *Harness) plugins() ([]plugin, error) {
	out, err := h.run("plugin", "list", "--json")
	if err != nil {
		return nil, err
	}
	var ps []plugin
	if err := json.Unmarshal([]byte(jsonPart(out)), &ps); err != nil {
		return nil, fmt.Errorf("reading claude plugin list: %v", err)
	}
	return ps, nil
}

// listing returns the plugin listing Installed read last, consuming it, or
// lists the plugins when Installed has not.
func (h *Harness) listing() ([]plugin, error) {
	if h.listed != nil {
		ps := *h.listed
		h.listed = nil
		return ps, nil
	}
	return h.plugins()
}

// Installed reads the plugin's version from claude plugin list. The listing
// is kept for the Install that follows it.
func (h *Harness) Installed() (string, bool, error) {
	h.listed = nil
	plugins, err := h.plugins()
	if err != nil {
		return "", false, err
	}
	h.listed = &plugins
	for _, p := range plugins {
		if p.ID == pluginID && p.Scope == "user" {
			return "v" + strings.TrimPrefix(p.Version, "v"), true, nil
		}
	}
	return "", false, nil
}

// Source is the marketplace source for a binary version: the release tag
// of the prep repository, or PREP_PLUGIN_SOURCE.
func Source(version string) (string, error) {
	if s := os.Getenv(SourceEnv); s != "" {
		return s, nil
	}
	if !update.IsRelease(version) {
		return "", fmt.Errorf("this is a development build (%s): set %s to a prep checkout, or install a release", version, SourceEnv)
	}
	return "fluid-movement/prep#" + version, nil
}

// Install pins the marketplace to the source for version and installs the
// plugin at user scope. Re-adding the marketplace moves the pin, so it is
// removed first when present; that uninstalls every plugin from it, so the
// other user-scope plugins from it (such as token-ledger) are installed
// again afterwards. Those that fail, and those at other scopes, which it
// cannot restore, come back as warnings.
func (h *Harness) Install(version string) ([]string, error) {
	defer func() { h.listed = nil }()
	src, err := Source(version)
	if err != nil {
		return nil, err
	}
	var warnings, others []string
	present, prev, err := h.marketplaceSource()
	if err != nil {
		return nil, err
	}
	if present {
		plugins, err := h.listing()
		if err != nil {
			return nil, err
		}
		for _, p := range plugins {
			if p.ID == pluginID || !strings.HasSuffix(p.ID, "@"+marketplace) {
				continue
			}
			if p.Scope == "user" {
				others = append(others, p.ID)
			} else {
				warnings = append(warnings, fmt.Sprintf("%s (%s scope) was uninstalled with the marketplace; install it again with claude plugin install %s --scope %s", p.ID, p.Scope, p.ID, p.Scope))
			}
		}
		if _, err := h.run("plugin", "marketplace", "remove", marketplace); err != nil {
			return nil, err
		}
	}
	if _, err := h.run("plugin", "marketplace", "add", src); err != nil {
		if present {
			return nil, h.restore(prev, others, err)
		}
		return nil, err
	}
	out, err := h.run("plugin", "install", pluginID, "--scope", "user", "--json")
	if err != nil {
		return nil, err
	}
	if err := checkResult(out); err != nil {
		return nil, err
	}
	for _, id := range others {
		out, err := h.run("plugin", "install", id, "--scope", "user", "--json")
		if err == nil {
			err = checkResult(out)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s was uninstalled with the marketplace and could not be installed again: %v", id, err))
		}
	}
	return warnings, nil
}

// restore adds the marketplace back from its previous source after adding
// the new one failed, with the plugin and the other user-scope plugins
// removing it uninstalled, and returns the failure saying how that went.
func (h *Harness) restore(prev string, others []string, failed error) error {
	if prev == "" {
		return fmt.Errorf("%v; the prep marketplace was removed and its previous source is unknown: run prep setup again", failed)
	}
	if _, err := h.run("plugin", "marketplace", "add", prev); err != nil {
		return fmt.Errorf("%v; adding the previous marketplace %s back failed too: %v", failed, prev, err)
	}
	var lost []string
	for _, id := range append([]string{pluginID}, others...) {
		out, err := h.run("plugin", "install", id, "--scope", "user", "--json")
		if err == nil {
			err = checkResult(out)
		}
		if err != nil {
			lost = append(lost, id)
		}
	}
	if len(lost) > 0 {
		return fmt.Errorf("%v; restored the marketplace from %s, but not %s", failed, prev, strings.Join(lost, ", "))
	}
	return fmt.Errorf("%v; kept the previous marketplace %s", failed, prev)
}

// Remove uninstalls the plugin from every scope it is installed in, and
// removes the marketplace when no other plugin from it remains installed:
// removing it would uninstall those too (such as token-ledger). It reports
// whether it removed anything.
func (h *Harness) Remove() (bool, error) {
	defer func() { h.listed = nil }()
	h.listed = nil
	plugins, err := h.plugins()
	if err != nil {
		return false, err
	}
	removed, others := false, false
	var failed []string
	for _, p := range plugins {
		if p.ID != pluginID {
			if strings.HasSuffix(p.ID, "@"+marketplace) {
				others = true
			}
			continue
		}
		switch p.Scope {
		case "user", "project", "local":
		default:
			// Managed or synced installs are not prep's to remove.
			failed = append(failed, fmt.Sprintf("%s is installed at %s scope, which claude plugin uninstall cannot remove", pluginID, p.Scope))
			continue
		}
		out, err := h.runIn(p.ProjectPath, "plugin", "uninstall", pluginID, "--scope", p.Scope, "--json")
		if err == nil {
			err = checkResult(out)
		}
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s scope: %v", p.Scope, err))
			continue
		}
		removed = true
	}
	if len(failed) > 0 {
		// The plugin is still installed somewhere: keep its marketplace.
		return removed, errors.New(strings.Join(failed, "; "))
	}
	if others {
		return removed, nil
	}
	if present, err := h.hasMarketplace(); err != nil {
		return removed, err
	} else if present {
		if _, err := h.run("plugin", "marketplace", "remove", marketplace); err != nil {
			return removed, err
		}
		removed = true
	}
	return removed, nil
}

func (h *Harness) hasMarketplace() (bool, error) {
	present, _, err := h.marketplaceSource()
	return present, err
}

// marketplaceSource reports whether the prep marketplace is added and the
// source marketplace add would take to add it again ("" when the listing
// does not say).
func (h *Harness) marketplaceSource() (bool, string, error) {
	out, err := h.run("plugin", "marketplace", "list", "--json")
	if err != nil {
		return false, "", err
	}
	var ms []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
		Repo   string `json:"repo"`
		Ref    string `json:"ref"`
		URL    string `json:"url"`
		Path   string `json:"path"`
	}
	if err := json.Unmarshal([]byte(jsonPart(out)), &ms); err != nil {
		return false, "", fmt.Errorf("reading claude plugin marketplace list: %v", err)
	}
	for _, m := range ms {
		if m.Name != marketplace {
			continue
		}
		src := ""
		switch m.Source {
		case "directory":
			src = m.Path
		case "github":
			src = m.Repo
		case "git", "url":
			src = m.URL
		}
		if src != "" && m.Ref != "" {
			src += "#" + m.Ref
		}
		return true, src, nil
	}
	return false, "", nil
}

// checkResult reads the JSON object Claude Code prints as the last line of
// install and uninstall with --json.
func checkResult(out string) error {
	var r struct {
		Outcome string `json:"outcome"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(lastLine(out)), &r); err != nil {
		return fmt.Errorf("unexpected output from claude: %s", strings.TrimSpace(out))
	}
	if r.Outcome != "ok" {
		return errors.New(r.Message)
	}
	return nil
}

// jsonPart drops anything Claude Code prints before a JSON document.
func jsonPart(out string) string {
	if k := strings.IndexAny(out, "[{"); k >= 0 {
		return out[k:]
	}
	return lastLine(out)
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}
