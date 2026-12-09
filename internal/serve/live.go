package serve

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
)

// Live updates (proposal r3, "Live path"). A page route requested with
// Accept: text/event-stream is a stream: one goroutine per visible tab. It
// ticks, stats a cached list of the directories under .prep/ (except
// local/), and every fileEvery also the cached files, to fingerprint what
// the route shows. A per-project memo loads when the fingerprint moved and
// the stream sends the rendered HTML only when its hash changed. There is no
// file watcher: with no open stream nothing runs.

const (
	// Tick intervals of a project route and of the overview.
	projectTick  = 500 * time.Millisecond
	overviewTick = 2 * time.Second
	// fileEvery is how often the cached file list is stat'ed for in-place
	// edits; directory mtimes cover prep's writes and git operations.
	fileEvery = 5 * time.Second
	// minLoadGap spaces a memo's loads: back-to-back loads starved the
	// writers of agents in a probe. It is a little under projectTick so
	// that timer jitter never skips a tick.
	minLoadGap = 400 * time.Millisecond
	// memoTTL is how long an unused memo (and its caches) is kept.
	memoTTL = 2 * time.Minute
	// buildEvery is how often the daemon compares its executable's build ID
	// with the one it runs (while streams are open).
	buildEvery = 5 * time.Second
)

// updatedMessage is what a page shows once the executable has a new build.
const updatedMessage = "prep was updated; run prep serve start"

// buildChanged reports whether the executable now has another build ID than
// the one this daemon runs. The executable is read at most every buildEvery,
// shared by all streams.
func (s *Server) buildChanged(now time.Time) bool {
	s.bmu.Lock()
	defer s.bmu.Unlock()
	if s.buildAt.IsZero() || now.Sub(s.buildAt) >= buildEvery {
		s.buildAt = now
		s.buildNow = s.cfg.ReadBuild()
	}
	return s.buildNow != s.cfg.Build
}

// stats counts the periodic work, so tests can show that none happens
// without an open stream.
type stats struct {
	ticks, polls, loads, sends atomic.Int64
}

// ---- change detection ----

type fileStat struct {
	mtime int64
	size  int64
}

// tracker fingerprints a project's records without reading them: the
// mtimes of the directories under .prep/ (except local/) and of the files
// in them. Its generation grows whenever a poll sees a change.
type tracker struct {
	mu      sync.Mutex
	root    string
	known   bool
	dirs    map[string]int64
	files   map[string]fileStat
	filesAt time.Time
	gen     uint64
}

// poll stats the cached directories (re-listing a changed one) and, when
// files is set or fileEvery has passed, the cached files. It returns the
// generation: equal generations mean nothing changed in between.
func (t *tracker) poll(now time.Time, files bool, st *stats) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	st.polls.Add(1)
	if !t.known {
		t.walk()
		t.known, t.filesAt = true, now
		t.gen++
		return t.gen
	}
	changed := false
	rewalk := false
	for dir, mtime := range t.dirs {
		fi, err := os.Stat(dir)
		if err != nil {
			rewalk = true
			break
		}
		if m := fi.ModTime().UnixNano(); m != mtime {
			t.dirs[dir] = m
			t.relist(dir)
			changed = true
		}
	}
	if rewalk {
		t.walk()
		changed = true
	}
	if files || now.Sub(t.filesAt) >= fileEvery {
		t.filesAt = now
		for p, old := range t.files {
			fi, err := os.Stat(p)
			cur := fileStat{}
			if err == nil {
				cur = fileStat{fi.ModTime().UnixNano(), fi.Size()}
			}
			if err != nil || cur != old {
				t.files[p] = cur
				changed = true
			}
		}
	}
	if changed {
		t.gen++
	}
	return t.gen
}

// walk lists everything afresh.
func (t *tracker) walk() {
	t.dirs, t.files = map[string]int64{}, map[string]fileStat{}
	t.addDir(filepath.Join(t.root, mdstore.Dir))
}

// addDir records dir, its files and its subdirectories (not .prep/local).
func (t *tracker) addDir(dir string) {
	fi, err := os.Stat(dir)
	if err != nil {
		return
	}
	t.dirs[dir] = fi.ModTime().UnixNano()
	t.relist(dir)
}

// relist reads one directory: new files and subdirectories are recorded,
// vanished ones forgotten.
func (t *tracker) relist(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	present := map[string]bool{}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		present[p] = true
		if e.IsDir() {
			if dir == filepath.Join(t.root, mdstore.Dir) && e.Name() == "local" {
				continue
			}
			if _, ok := t.dirs[p]; !ok {
				t.addDir(p)
			}
			continue
		}
		if _, ok := t.files[p]; !ok {
			if info, err := e.Info(); err == nil {
				t.files[p] = fileStat{info.ModTime().UnixNano(), info.Size()}
			}
		}
	}
	for p := range t.files {
		if filepath.Dir(p) == dir && !present[p] {
			delete(t.files, p)
		}
	}
	for d := range t.dirs {
		if filepath.Dir(d) == dir && !present[d] {
			t.forget(d)
		}
	}
}

func (t *tracker) forget(dir string) {
	prefix := dir + string(filepath.Separator)
	for d := range t.dirs {
		if d == dir || strings.HasPrefix(d, prefix) {
			delete(t.dirs, d)
		}
	}
	for p := range t.files {
		if strings.HasPrefix(p, prefix) {
			delete(t.files, p)
		}
	}
}

// ---- the memo ----

// memo is one project's loaded data, shared by every stream and page
// request for it. It loads one at a time, at most once per minLoadGap, and
// stores the fingerprint taken before the load: a write during a load makes
// the next poll differ, so the next tick loads again.
type memo struct {
	mu   sync.Mutex
	fp   uint64
	has  bool
	tree *domain.Tree
	err  error
	ver  uint64
	last time.Time
}

// projState is what the server keeps per project root.
type projState struct {
	tracker *tracker
	memo    *memo
	used    time.Time
}

// ensure brings the memo up to date and returns the last good tree, the
// error of the last load (nil when it succeeded) and a version that grows
// with every load. force skips the load spacing (page requests).
func (s *Server) ensure(ps *projState, now time.Time, force bool) (*domain.Tree, error, uint64) {
	m := ps.memo
	m.mu.Lock()
	defer m.mu.Unlock()
	fp := ps.tracker.poll(now, force, &s.stats) // before the load, on purpose
	if m.has && m.fp == fp {
		return m.tree, m.err, m.ver
	}
	if m.has && !force && now.Sub(m.last) < minLoadGap {
		return m.tree, m.err, m.ver
	}
	m.last = now
	s.stats.loads.Add(1)
	tree, err := s.loader(ps.tracker.root)
	if err == nil {
		m.tree = tree
	}
	m.err, m.fp, m.has = err, fp, true
	m.ver++
	return m.tree, m.err, m.ver
}

// acquire returns the state of a project root, creating it, and drops the
// states that nobody has used for memoTTL.
func (s *Server) acquire(root string) *projState {
	now := s.cfg.Now()
	s.smu.Lock()
	defer s.smu.Unlock()
	for k, ps := range s.states {
		if k != root && now.Sub(ps.used) > memoTTL {
			delete(s.states, k)
		}
	}
	ps := s.states[root]
	if ps == nil {
		ps = &projState{tracker: &tracker{root: root}, memo: &memo{}}
		s.states[root] = ps
	}
	ps.used = now
	return ps
}

// snapshot is what page requests read a project through: the last good
// tree (nil when no load has succeeded) and the last load's error.
func (s *Server) snapshot(root string) (*domain.Tree, error) {
	t, err, _ := s.ensure(s.acquire(root), s.cfg.Now(), true)
	return t, err
}

// read is what page handlers read a project through. A stream's own render
// takes what the memo holds: the stream already asked the memo, on its tick,
// and a second forced load here would defeat the spacing of loads.
func (s *Server) read(w http.ResponseWriter, root string) (*domain.Tree, error) {
	if _, ok := w.(*bufWriter); ok {
		m := s.acquire(root).memo
		m.mu.Lock()
		tree, err, has := m.tree, m.err, m.has
		m.mu.Unlock()
		if has {
			return tree, err
		}
	}
	return s.snapshot(root)
}

// ---- streams ----

// live serves a page route requested as an event stream; everything else
// goes to next.
func (s *Server) live(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/event-stream") && streamable(r.URL.Path) {
			s.stream(w, r, next)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// streamable is true for the page routes: the overview and a project's.
func streamable(path string) bool {
	return path == "/" || strings.HasPrefix(path, "/p/")
}

// routeRoots lists the project roots a route shows.
func (s *Server) routeRoots(path string) []string {
	es, err := s.entries()
	if err != nil {
		return nil
	}
	var roots []string
	for _, e := range es {
		if path == "/" || strings.HasPrefix(path, projectHref(e.Key)) {
			roots = append(roots, e.Root)
		}
	}
	return roots
}

type bufWriter struct {
	h    http.Header
	code int
	buf  bytes.Buffer
}

func (b *bufWriter) Header() http.Header         { return b.h }
func (b *bufWriter) Write(p []byte) (int, error) { return b.buf.Write(p) }
func (b *bufWriter) WriteHeader(code int)        { b.code = code }

func (s *Server) stream(w http.ResponseWriter, r *http.Request, next http.Handler) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	hello, _ := json.Marshal(map[string]string{"build": s.cfg.Build})
	fmt.Fprintf(w, "retry: 3000\nevent: hello\ndata: %s\n\n", hello)
	fl.Flush()

	interval := projectTick
	if r.URL.Path == "/" {
		interval = overviewTick
	}
	tick, stop := s.cfg.Tick(interval)
	defer stop()

	render := r.Clone(r.Context())
	render.Header = r.Header.Clone()
	render.Header.Del("Accept")

	var lastSig string
	var lastHash [sha256.Size]byte
	sent, updated := false, false
	step := func() bool {
		now := s.cfg.Now()
		if !updated && s.buildChanged(now) {
			updated = true
			if _, err := fmt.Fprintf(w, "event: updated\ndata: %s\n\n", updatedMessage); err != nil {
				return false
			}
			fl.Flush()
		}
		var sig strings.Builder
		for _, root := range s.routeRoots(r.URL.Path) {
			_, _, ver := s.ensure(s.acquire(root), now, false)
			fmt.Fprintf(&sig, "%s=%d;", root, ver)
		}
		if sent && sig.String() == lastSig {
			return true
		}
		lastSig = sig.String()
		bw := &bufWriter{h: http.Header{}, code: http.StatusOK}
		next.ServeHTTP(bw, render)
		sum := sha256.Sum256(bw.buf.Bytes())
		if sent && sum == lastHash {
			return true
		}
		lastHash, sent = sum, true
		if _, err := fmt.Fprintf(w, "event: view\ndata: %s\n\n", strings.ReplaceAll(strings.TrimRight(bw.buf.String(), "\n"), "\n", "\ndata: ")); err != nil {
			return false
		}
		fl.Flush()
		s.stats.sends.Add(1)
		return true
	}
	alive := step()
	s.stats.ticks.Add(1)
	for alive {
		select {
		case <-r.Context().Done():
			return
		case <-s.quit:
			return
		case <-tick:
			alive = step()
			s.stats.ticks.Add(1)
		}
	}
}

// closeStreams ends every open stream; Run calls it on shutdown.
func (s *Server) closeStreams() { s.quitOnce.Do(func() { close(s.quit) }) }
