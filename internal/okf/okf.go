// Package okf is the knowledge store adapter: an Open Knowledge Format
// (OKF v0.2) bundle of markdown entries in .prep/knowledge.
package okf

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"gopkg.in/yaml.v3"
)

// Dir is the bundle location relative to the repository root.
const Dir = ".prep/knowledge"

// Store reads the knowledge bundle.
type Store struct {
	Root string // repository root
}

func (s *Store) Load() ([]*domain.Entry, []domain.Diagnostic, error) {
	base := filepath.Join(s.Root, filepath.FromSlash(Dir))
	var entries []*domain.Entry
	var diags []domain.Diagnostic
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipAll
			}
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") || d.Name() == "index.md" || d.Name() == "log.md" {
			return nil
		}
		rel, _ := filepath.Rel(base, p)
		bpath := "/" + filepath.ToSlash(rel)
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		e, perr := parseEntry(bpath, string(raw))
		if perr != nil {
			diags = append(diags, domain.Diagnostic{Code: domain.CodeKnowledgeFrontmatter, Severity: domain.SevError, Class: domain.ClassManual,
				File: Dir + bpath, Message: perr.Error(), Fix: "entries start with YAML frontmatter containing type, title and description"})
			return nil
		}
		entries = append(entries, e)
		return nil
	})
	sort.Slice(entries, func(a, b int) bool { return entries[a].Path < entries[b].Path })
	if err != nil {
		return entries, diags, err
	}
	_, stale, ierr := s.indexState(entries)
	if ierr != nil {
		return entries, diags, ierr
	}
	for _, k := range stale {
		diags = append(diags, domain.Diagnostic{Code: domain.CodeKnowledgeIndex, Severity: domain.SevWarning, Class: domain.ClassFixable,
			File: Dir + k, Message: "index file is missing, outdated or no longer needed", Fix: "run prep fmt or prep fix to regenerate the OKF index files"})
	}
	return entries, diags, nil
}

var linkRe = regexp.MustCompile(`\]\(([^)\s]+)\)`)

var (
	fencedRe   = regexp.MustCompile("(?ms)^\\s*(```|~~~).*?^\\s*(```|~~~)\\s*$")
	codeSpanRe = regexp.MustCompile("`[^`\\n]*`")
)

// StripCode removes fenced blocks and inline code so examples are not
// mistaken for links.
func StripCode(s string) string {
	return codeSpanRe.ReplaceAllString(fencedRe.ReplaceAllString(s, ""), "")
}

var fmClose = regexp.MustCompile(`(?m)^---[ \t]*$`)

// splitEntry separates an entry's frontmatter from its body. The
// frontmatter closes on a line that is exactly ---, so a ---- rule or a
// line starting with --- inside it does not end it.
func splitEntry(raw string) (fm, body string, err error) {
	raw = strings.TrimPrefix(strings.ReplaceAll(raw, "\r\n", "\n"), "\ufeff")
	if !strings.HasPrefix(raw, "---\n") {
		return "", "", fmt.Errorf("missing frontmatter")
	}
	rest := raw[4:]
	loc := fmClose.FindStringIndex(rest)
	if loc == nil {
		return "", "", fmt.Errorf("frontmatter is not closed with ---")
	}
	return rest[:loc[0]], rest[loc[1]:], nil
}

// ResolveLink resolves a link target written in the entry at from, a bundle
// path, to a clean bundle path: a target starting with / already is one, and
// any other is relative to from's directory. A link in text that is not an
// entry resolves from "/", the bundle root.
func ResolveLink(from, target string) string {
	if !strings.HasPrefix(target, "/") {
		target = path.Join(path.Dir(from), target)
	}
	return path.Clean(target)
}

func parseEntry(bpath, raw string) (*domain.Entry, error) {
	fm, body, err := splitEntry(raw)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := yaml.Unmarshal([]byte(fm), &m); err != nil {
		return nil, fmt.Errorf("frontmatter: %v", strings.TrimPrefix(err.Error(), "yaml: "))
	}
	e := &domain.Entry{Path: bpath, Size: len(raw), Body: strings.TrimSpace(body)}
	str := func(k string) string {
		if v, ok := m[k]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return ""
	}
	e.Type, e.Title, e.Description, e.Status = str("type"), str("title"), str("description"), str("status")
	if date, ok := m["date"].(time.Time); ok {
		m["date"] = date.Format("2006-01-02")
	}
	e.ID, e.Date, e.Issue = strings.TrimSuffix(path.Base(bpath), ".md"), str("date"), str("issue")
	if !domain.ValidID(e.ID) || (e.Type != "decision" && e.Type != "finding") {
		e.ID = ""
	}
	e.Outcome, _ = m["outcome"].(bool)
	switch v := m["supersedes"].(type) {
	case string:
		e.Supersedes = []string{v}
	case []any:
		for _, x := range v {
			e.Supersedes = append(e.Supersedes, fmt.Sprint(x))
		}
	}
	switch v := m["scope"].(type) {
	case string:
		e.Scope = []string{v}
	case []any:
		for _, x := range v {
			e.Scope = append(e.Scope, fmt.Sprint(x))
		}
	}
	seen := map[string]bool{}
	for _, l := range linkRe.FindAllStringSubmatch(StripCode(body), -1) {
		t := l[1]
		if k := strings.IndexByte(t, '#'); k >= 0 {
			t = t[:k]
		}
		if t == "" || strings.Contains(t, "://") || strings.HasPrefix(t, "mailto:") || !strings.HasSuffix(t, ".md") {
			continue
		}
		t = ResolveLink(bpath, t)
		if !seen[t] {
			seen[t] = true
			e.Links = append(e.Links, t)
		}
	}
	return e, nil
}
