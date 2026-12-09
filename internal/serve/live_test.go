package serve

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/projects"
)

// fakeClock is the clock of the streams: a stream ticks only when fire is
// called, and fire returns once every stream has finished the tick.
type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	tickers map[chan time.Time]bool
}

func newClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC), tickers: map[chan time.Time]bool{}}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Tick(time.Duration) (<-chan time.Time, func()) {
	ch := make(chan time.Time, 1)
	c.mu.Lock()
	c.tickers[ch] = true
	c.mu.Unlock()
	return ch, func() {
		c.mu.Lock()
		delete(c.tickers, ch)
		c.mu.Unlock()
	}
}

func (c *fakeClock) active() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.tickers)
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

// fire moves the clock by d and ticks every open stream once.
func (c *fakeClock) fire(t *testing.T, s *Server, d time.Duration) {
	t.Helper()
	c.advance(d)
	before := s.stats.ticks.Load()
	c.mu.Lock()
	n := int64(len(c.tickers))
	for ch := range c.tickers {
		ch <- c.now
	}
	c.mu.Unlock()
	waitFor(t, "the streams to finish a tick", func() bool { return s.stats.ticks.Load() >= before+n })
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 2000 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// liveFixture is a server on a real listener with the fake clock.
type liveFixture struct {
	s    *Server
	clk  *fakeClock
	root string
	ids  map[string]string
	base string
}

func newLive(t *testing.T) *liveFixture {
	t.Helper()
	return newLiveWith(t, func() string { return "testbuild" })
}

// newLiveWith is newLive with the executable's build reader injected.
func newLiveWith(t *testing.T, readBuild func() string) *liveFixture {
	t.Helper()
	root, ids := fixture(t, fixtureID)
	clk := newClock()
	ps := []projects.Project{{Root: root, ID: fixtureID, Name: "fixture"}}
	s, err := New(Config{Build: "testbuild", ReadBuild: readBuild, Log: log.New(io.Discard, "", 0), Now: clk.Now, Tick: clk.Tick,
		Projects: func() ([]projects.Project, error) { return ps, nil }})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	srv := &http.Server{Handler: s.Handler(port)}
	go srv.Serve(ln)
	t.Cleanup(func() { s.closeStreams(); srv.Close() })
	return &liveFixture{s: s, clk: clk, root: root, ids: ids, base: "http://127.0.0.1:" + strconv.Itoa(port)}
}

type sseEvent struct{ name, data string }

// open starts a stream of path and returns its events and a close func.
func (f *liveFixture) open(t *testing.T, path string) (<-chan sseEvent, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", f.base+path, nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	events := make(chan sseEvent, 64)
	go func() {
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(nil, 1<<24)
		var ev sseEvent
		var data []string
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "":
				if ev.name != "" {
					ev.data = strings.Join(data, "\n")
					events <- ev
				}
				ev, data = sseEvent{}, nil
			case strings.HasPrefix(line, "event: "):
				ev.name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				data = append(data, strings.TrimPrefix(line, "data: "))
			}
		}
		close(events)
	}()
	closed := false
	stop := func() {
		if !closed {
			closed = true
			cancel()
		}
	}
	t.Cleanup(stop)
	return events, stop
}

func next(t *testing.T, ev <-chan sseEvent) sseEvent {
	t.Helper()
	select {
	case e, ok := <-ev:
		if !ok {
			t.Fatal("stream closed")
		}
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("no event within 5 s")
	}
	return sseEvent{}
}

// connect opens a stream and reads its hello and first view.
func (f *liveFixture) connect(t *testing.T, path string) (<-chan sseEvent, func(), string) {
	t.Helper()
	ev, stop := f.open(t, path)
	if h := next(t, ev); h.name != "hello" || !strings.Contains(h.data, `"build":"testbuild"`) {
		t.Fatalf("first event %+v, want hello with the build", h)
	}
	v := next(t, ev)
	if v.name != "view" {
		t.Fatalf("second event %+v, want view", v)
	}
	return ev, stop, v.data
}

// newIssue adds an issue through the store, as an agent's prep write does.
func newIssue(t *testing.T, root, title string) {
	t.Helper()
	st := mdstore.Open(root)
	tr, err := domain.Load(st, &okf.Store{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	var entropy io.Reader = rand.NewChaCha8([32]byte{byte(len(title)), 7})
	c, err := tr.PlanNew(domain.NewIssueInput{Title: title, Kind: domain.KindCode, Body: "body", Entropy: entropy}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Apply(c); err != nil {
		t.Fatal(err)
	}
}

func issueFile(root, id string) string {
	return filepath.Join(root, mdstore.Dir, "issues", id, "issue.md")
}

func TestStreamSendsHelloThenViewThenOnlyChanges(t *testing.T) {
	f := newLive(t)
	ev, _, view := f.connect(t, "/p/"+fixtureID+"/")
	if !strings.Contains(view, "lone") || !strings.Contains(view, `<main class="frame page"`) {
		t.Fatalf("first view lacks the issues:\n%s", view)
	}
	sends := f.s.stats.sends.Load()
	for range 3 {
		f.clk.fire(t, f.s, projectTick)
	}
	if got := f.s.stats.sends.Load(); got != sends {
		t.Fatalf("idle ticks sent %d views", got-sends)
	}
	// A change that alters the records but not the page loads and sends nothing.
	loads := f.s.stats.loads.Load()
	time.Sleep(20 * time.Millisecond)
	tmp := filepath.Join(f.root, mdstore.Dir, "issues", "scratch.tmp")
	if err := os.WriteFile(tmp, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Remove(tmp)
	f.clk.fire(t, f.s, projectTick)
	if f.s.stats.loads.Load() == loads {
		t.Fatal("a directory change did not load")
	}
	if got := f.s.stats.sends.Load(); got != sends {
		t.Fatalf("an unchanged page was sent again (%d sends)", got-sends)
	}
	// A real change sends.
	time.Sleep(20 * time.Millisecond)
	newIssue(t, f.root, "freshly added")
	f.clk.fire(t, f.s, projectTick)
	if v := next(t, ev); v.name != "view" || !strings.Contains(v.data, "freshly added") {
		t.Fatalf("event %+v lacks the new issue", v)
	}
}

// A new executable (an upgrade by another tool) is seen within buildEvery of
// the streams' ticks, announced once per stream, and read at most once per
// buildEvery however many streams are open.
func TestStreamSaysWhenTheExecutableHasAnotherBuild(t *testing.T) {
	var mu sync.Mutex
	build, reads := "testbuild", 0
	read := func() string {
		mu.Lock()
		defer mu.Unlock()
		reads++
		return build
	}
	f := newLiveWith(t, read)
	ev, _ := f.open(t, "/p/"+fixtureID+"/")
	if h := next(t, ev); h.name != "hello" || !strings.Contains(h.data, `"build":"testbuild"`) {
		t.Fatalf("first event %+v, want hello with the build", h)
	}
	if v := next(t, ev); v.name != "view" {
		t.Fatalf("second event %+v, want view", v)
	}
	mu.Lock()
	build = "newbuild"
	mu.Unlock()
	// Nine ticks of projectTick (4.5 s) pass without a check.
	for range int(buildEvery/projectTick) - 1 {
		f.clk.fire(t, f.s, projectTick)
	}
	select {
	case e := <-ev:
		t.Fatalf("event %+v before the build check was due", e)
	default:
	}
	f.clk.fire(t, f.s, projectTick)
	if u := next(t, ev); u.name != "updated" || u.data != updatedMessage {
		t.Fatalf("event %+v, want updated", u)
	}
	for range 3 {
		f.clk.fire(t, f.s, projectTick)
	}
	select {
	case e := <-ev:
		t.Fatalf("the stream announced the update again: %+v", e)
	default:
	}
	mu.Lock()
	defer mu.Unlock()
	if reads != 2 {
		t.Fatalf("the executable was read %d times, want 2 (the start and the 5 s check)", reads)
	}
	// A page opened now is told at once.
	ev2, _ := f.open(t, "/p/"+fixtureID+"/")
	if h := next(t, ev2); h.name != "hello" || !strings.Contains(h.data, `"build":"testbuild"`) {
		t.Fatalf("hello = %+v", h)
	}
	if u := next(t, ev2); u.name != "updated" {
		t.Fatalf("a new page was not told: %+v", u)
	}
}

func TestStreamIsOnlyForPageRoutes(t *testing.T) {
	f := newLive(t)
	req, _ := http.NewRequest("GET", f.base+"/_prep/gallery", nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); strings.HasPrefix(ct, "text/event-stream") {
		t.Fatal("the gallery streams")
	}
	if f.clk.active() != 0 {
		t.Fatal("a ticker is running")
	}
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestChangesReachAnOpenStream(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		tick  time.Duration
		ticks int // ticks until the change must be visible
		edit  func(t *testing.T, f *liveFixture)
		want  string
	}{
		{"a prep write by temp file and rename", "/p/" + fixtureID + "/", projectTick, 1, func(t *testing.T, f *liveFixture) {
			newIssue(t, f.root, "written by prep")
		}, "written by prep"},
		{"a git checkout of a changed issue file", "/p/" + fixtureID + "/", projectTick, 1, func(t *testing.T, f *liveFixture) {
			git(t, f.root, "checkout", "HEAD~1", "--", mdstore.Dir)
		}, "lone"},
		{"an in-place edit", "/p/" + fixtureID + "/", projectTick, int(fileEvery / projectTick), func(t *testing.T, f *liveFixture) {
			p := issueFile(f.root, f.ids["lone"])
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(strings.ReplaceAll(string(b), "lone", "LONE")), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "LONE"},
		{"a prep write seen from the overview", "/", overviewTick, 1, func(t *testing.T, f *liveFixture) {
			newIssue(t, f.root, "one more")
		}, "5 issues"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newLive(t)
			if strings.Contains(c.name, "git") {
				git(t, f.root, "init", "-q")
				git(t, f.root, "add", "-A")
				git(t, f.root, "commit", "-q", "-m", "one")
				p := issueFile(f.root, f.ids["lone"])
				b, _ := os.ReadFile(p)
				os.WriteFile(p, []byte(strings.ReplaceAll(string(b), "lone", "changed")), 0o644)
				git(t, f.root, "commit", "-q", "-am", "two")
			}
			ev, _, first := f.connect(t, c.path)
			if strings.Contains(first, c.want) && !strings.Contains(c.name, "git") {
				t.Fatalf("the first view already has %q", c.want)
			}
			time.Sleep(20 * time.Millisecond)
			c.edit(t, f)
			sends := f.s.stats.sends.Load()
			for i := 1; i < c.ticks; i++ {
				f.clk.fire(t, f.s, c.tick)
				if f.s.stats.sends.Load() != sends {
					t.Fatalf("seen after %d ticks, before the file tick", i)
				}
			}
			f.clk.fire(t, f.s, c.tick)
			v := next(t, ev)
			if v.name != "view" || !strings.Contains(v.data, c.want) {
				t.Fatalf("after %d ticks the view lacks %q", c.ticks, c.want)
			}
		})
	}
}

func TestMemoStoresTheFingerprintTakenBeforeTheLoad(t *testing.T) {
	f := newLive(t)
	ev, _, _ := f.connect(t, "/p/"+fixtureID+"/")
	real := f.s.loader
	var once sync.Once
	f.s.loader = func(root string) (*domain.Tree, error) {
		tr, err := real(root)
		// A write lands while the load is running, after it read the records.
		once.Do(func() { newIssue(t, root, "written during the load") })
		return tr, err
	}
	time.Sleep(20 * time.Millisecond)
	newIssue(t, f.root, "before the load")
	f.clk.fire(t, f.s, projectTick)
	if v := next(t, ev); !strings.Contains(v.data, "before the load") || strings.Contains(v.data, "written during the load") {
		t.Fatalf("first reload: %.300s", v.data)
	}
	f.clk.fire(t, f.s, projectTick)
	if v := next(t, ev); !strings.Contains(v.data, "written during the load") {
		t.Fatal("the write during the load was not seen on the next tick")
	}
}

func TestMemoLoadsOneAtATimeAtMostOncePerInterval(t *testing.T) {
	f := newLive(t)
	var running, peak, calls int
	var mu sync.Mutex
	real := f.s.loader
	f.s.loader = func(root string) (*domain.Tree, error) {
		mu.Lock()
		running++
		calls++
		peak = max(peak, running)
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		defer func() { mu.Lock(); running--; mu.Unlock() }()
		return real(root)
	}
	ps := f.s.acquire(f.root)
	now := f.clk.Now()
	f.s.ensure(ps, now, false)
	var wg sync.WaitGroup
	for range 4 {
		time.Sleep(20 * time.Millisecond)
		newIssue(t, f.root, "n"+strconv.Itoa(calls))
		wg.Add(4)
		for range 4 {
			go func() { defer wg.Done(); f.s.ensure(ps, now, false) }()
		}
		wg.Wait()
		now = now.Add(projectTick / 10) // far less than one interval
	}
	if peak != 1 {
		t.Errorf("%d loads ran at once", peak)
	}
	if calls != 1 {
		t.Errorf("%d loads within one interval, want 1", calls)
	}
	now = now.Add(projectTick)
	f.s.ensure(ps, now, false)
	if calls != 2 {
		t.Errorf("%d loads after the interval passed, want 2", calls)
	}
}

func TestNoStreamNoWork(t *testing.T) {
	f := newLive(t)
	_, stop, _ := f.connect(t, "/p/"+fixtureID+"/")
	if f.clk.active() != 1 {
		t.Fatalf("%d tickers for one stream", f.clk.active())
	}
	stop()
	waitFor(t, "the ticker to stop", func() bool { return f.clk.active() == 0 })
	newIssue(t, f.root, "nobody is looking")
	polls, loads, ticks := f.s.stats.polls.Load(), f.s.stats.loads.Load(), f.s.stats.ticks.Load()
	for range 20 {
		f.clk.fire(t, f.s, overviewTick)
	}
	time.Sleep(50 * time.Millisecond)
	if f.s.stats.polls.Load() != polls || f.s.stats.loads.Load() != loads || f.s.stats.ticks.Load() != ticks {
		t.Error("work happened with no open stream")
	}
}

func TestUnusedMemoIsDropped(t *testing.T) {
	f := newLive(t)
	other := t.TempDir()
	if _, err := f.s.snapshot(f.root); err != nil {
		t.Fatal(err)
	}
	f.clk.advance(memoTTL / 2)
	f.s.acquire(other)
	if len(f.s.states) != 2 {
		t.Fatalf("%d memos, want 2 while in use", len(f.s.states))
	}
	f.clk.advance(memoTTL)
	f.s.acquire(other)
	if _, ok := f.s.states[f.root]; ok || len(f.s.states) != 1 {
		t.Fatalf("the unused memo was kept: %d memos", len(f.s.states))
	}
}

func TestFailedLoadKeepsTheLastGoodViewAndSaysSo(t *testing.T) {
	f := newLive(t)
	ev, _, _ := f.connect(t, "/p/"+fixtureID+"/")
	real := f.s.loader
	var fail bool
	f.s.loader = func(root string) (*domain.Tree, error) {
		if fail {
			return nil, errors.New("disk on fire")
		}
		return real(root)
	}
	fail = true
	time.Sleep(20 * time.Millisecond)
	newIssue(t, f.root, "while broken")
	f.clk.fire(t, f.s, projectTick)
	v := next(t, ev)
	if !strings.Contains(v.data, "last update failed: disk on fire") || !strings.Contains(v.data, "lone") {
		t.Fatalf("the failed view lacks the note or the last good rows:\n%.600s", v.data)
	}
	if strings.Contains(v.data, "while broken") {
		t.Fatal("the failed view shows data that never loaded")
	}
	fail = false
	time.Sleep(20 * time.Millisecond)
	newIssue(t, f.root, "after repair")
	f.clk.fire(t, f.s, projectTick)
	v = next(t, ev)
	if strings.Contains(v.data, "last update failed") || !strings.Contains(v.data, "after repair") {
		t.Fatalf("the repaired view still carries the note:\n%.600s", v.data)
	}
}

func TestPagesDoNotDependOnTheServerClock(t *testing.T) {
	root, ids := fixture(t, fixtureID)
	render := func(now time.Time) map[string]string {
		s, err := New(Config{Build: "b", ReadBuild: func() string { return "b" }, Now: func() time.Time { return now },
			Projects: func() ([]projects.Project, error) {
				return []projects.Project{{Root: root, ID: fixtureID, Name: "fixture"}}, nil
			}})
		if err != nil {
			t.Fatal(err)
		}
		h := s.Handler(testPort)
		out := map[string]string{}
		for _, p := range []string{"/", "/p/" + fixtureID + "/", "/p/" + fixtureID + "/i/" + ids["alpha"], "/_prep/gallery"} {
			out[p] = get(h, p).Body.String()
		}
		return out
	}
	a, b := render(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), render(time.Date(2031, 6, 7, 8, 9, 10, 0, time.UTC))
	for p := range a {
		if a[p] != b[p] {
			t.Errorf("%s depends on the server clock", p)
		}
	}
	if g := a["/_prep/gallery"]; !strings.Contains(g, `<time data-c="time" datetime="2026-01-02T09:30:00Z">2026-01-02 09:30 UTC</time>`) {
		t.Error("the gallery lacks an absolute <time>")
	}
}

func TestLiveElementIsServedWithIdiomorph(t *testing.T) {
	h, _ := fixtureServer(t)
	if body := get(h, "/p/"+fixtureID+"/").Body.String(); !strings.Contains(body, `<prep-live build="testbuild">`) {
		t.Error("the page lacks <prep-live> with its build")
	}
	for _, p := range []string{"prep-live.js", "prep-time.js", "vendor/idiomorph.esm.js", "vendor/idiomorph.LICENSE"} {
		if w := get(h, "/_prep/static/js/"+p); w.Code != 200 {
			t.Errorf("%s: status %d", p, w.Code)
		}
	}
	w := get(h, "/")
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe") {
		t.Errorf("CSP %q", csp)
	}
}
