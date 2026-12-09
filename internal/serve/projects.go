package serve

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/projects"
)

// entry is a project to show with the key its URLs use.
type entry struct {
	projects.Project
	Key string
}

// entries lists the projects to show: the registry as stored (never
// pruned or saved), linked worktrees hidden, each with its key.
func (s *Server) entries() ([]entry, error) {
	all, err := s.cfg.Projects()
	if err != nil {
		return nil, err
	}
	return keyed(projects.Main(all)), nil
}

// keyed gives each project its URL key: the permanent project ID, with a
// short hash of the root appended only when two clones share the ID; a
// project without an ID is r-<roothash>.
func keyed(ps []projects.Project) []entry {
	shared := map[string]int{}
	for _, p := range ps {
		shared[p.ID]++
	}
	out := make([]entry, 0, len(ps))
	for _, p := range ps {
		e := entry{Project: p}
		switch {
		case p.ID == "":
			e.Key = "r-" + rootHash(p.Root)
		case shared[p.ID] > 1:
			e.Key = p.ID + "-" + rootHash(p.Root)
		default:
			e.Key = p.ID
		}
		out = append(out, e)
	}
	return out
}

func rootHash(root string) string {
	sum := sha256.Sum256([]byte(root))
	return hex.EncodeToString(sum[:])[:6]
}

// find returns the project a key names.
func (s *Server) find(key string) (entry, bool, error) {
	es, err := s.entries()
	if err != nil {
		return entry{}, false, err
	}
	for _, e := range es {
		if e.Key == key {
			return e, true, nil
		}
	}
	return entry{}, false, nil
}

// load reads a project's records through the store's no-create lock, so a
// read never writes in the project. A missing root is E_NOT_FOUND and a
// newer schema is the domain's E_SCHEMA error.
func load(root string) (*domain.Tree, error) {
	if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
		return nil, &domain.Error{Code: domain.ErrNotFound, Message: "not found at " + root}
	}
	if st, err := os.Stat(filepath.Join(root, mdstore.Dir)); err != nil || !st.IsDir() {
		return nil, &domain.Error{Code: domain.ErrNoProject, Message: fmt.Sprintf("no %s directory at %s", mdstore.Dir, root)}
	}
	st := mdstore.Open(root)
	st.NoCreateLock = true
	return domain.Load(st, &okf.Store{Root: root})
}
