// Package serve is prep's web UI: a read-only, local-only HTTP server that
// renders every registered project from prep's domain. Pages are server
// rendered html/template over the shared internal/view package, with plain
// CSS and ES modules embedded in the binary. It never imports internal/cli or
// internal/tui, and it never writes in a project or in the registry.
package serve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/projects"
)

// DefaultPort is the port prep serve listens on unless told otherwise.
const DefaultPort = 9239

// Config configures a Server; the zero value serves the real registry.
type Config struct {
	// Projects lists the registry read-only; default projects.Scan.
	Projects func() ([]projects.Project, error)
	// Build identifies this build in asset URLs; default BuildID().
	Build string
	// Version is the prep version /_prep/status reports.
	Version string
	// Log receives panics and server errors; default discards.
	Log *log.Logger
	// Now and Tick are the clock of the live streams; tests inject them.
	// Default time.Now and a time.Ticker.
	Now  func() time.Time
	Tick func(d time.Duration) (c <-chan time.Time, stop func())
	// ReadBuild reads the build ID of the executable the daemon runs from,
	// every buildEvery while a stream is open; default BuildID. Tests inject it.
	ReadBuild func() string
}

// Server renders the web UI.
type Server struct {
	cfg   Config
	pages map[string]*pageSet
	mux   *http.ServeMux
	css   string
	// sheets are the page-only stylesheets by name.
	sheets map[string]string

	// Live updates: per-project memos, the loader they call, the periodic
	// work counters and the stop signal of the streams.
	smu    sync.Mutex
	states map[string]*projState
	loader func(root string) (*domain.Tree, error)
	stats  stats
	// The build check of the streams: the executable's build ID, read at
	// most every buildEvery.
	bmu      sync.Mutex
	buildAt  time.Time
	buildNow string
	quit     chan struct{}
	quitOnce sync.Once
}

// New builds a server. It fails only when the embedded templates do not
// parse, which tests catch.
func New(cfg Config) (*Server, error) {
	if cfg.Projects == nil {
		cfg.Projects = projects.Scan
	}
	if cfg.Build == "" {
		cfg.Build = BuildID()
	}
	if cfg.Log == nil {
		cfg.Log = log.New(io.Discard, "", 0)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.ReadBuild == nil {
		cfg.ReadBuild = BuildID
	}
	if cfg.Tick == nil {
		cfg.Tick = func(d time.Duration) (<-chan time.Time, func()) {
			t := time.NewTicker(d)
			return t.C, t.Stop
		}
	}
	pages, err := parsePages()
	if err != nil {
		return nil, err
	}
	css, err := stylesheet()
	if err != nil {
		return nil, err
	}
	sheets := map[string]string{}
	for _, n := range pageSheets {
		if sheets[n], err = pageSheetCSS(n); err != nil {
			return nil, err
		}
	}
	s := &Server{cfg: cfg, pages: pages, css: css, sheets: sheets, mux: http.NewServeMux(),
		states: map[string]*projState{}, loader: load, quit: make(chan struct{})}
	s.routes()
	return s, nil
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /{$}", s.overview)
	s.mux.HandleFunc("GET /p/{key}/{$}", s.projectPage)
	s.mux.HandleFunc("GET /p/{key}/i/{id}", s.issuePage)
	s.mux.HandleFunc("GET /p/{key}/k/{$}", s.knowledgeList)
	s.mux.HandleFunc("GET /p/{key}/k/{path...}", s.entryView)
	s.mux.HandleFunc("GET /_prep/status", s.status)
	s.mux.HandleFunc("GET /_prep/gallery", s.gallery)
	s.mux.HandleFunc("GET /_prep/static/prep.css", s.serveCSS)
	s.mux.HandleFunc("GET /_prep/static/{file}", s.servePageSheet)
	s.mux.Handle("GET /_prep/static/js/", http.StripPrefix("/_prep/static/js/", s.staticJS()))
	s.mux.HandleFunc("/", s.notFound)
}

// Handler is the whole server for a listener on port: the guards around the
// routes. A request must name this machine as its Host on port, and may not
// come from another site.
func (s *Server) Handler(port int) http.Handler {
	allowed := map[string]bool{
		net.JoinHostPort("127.0.0.1", strconv.Itoa(port)): true,
		net.JoinHostPort("localhost", strconv.Itoa(port)): true,
	}
	return s.recoverer(guard(allowed, s.live(s.mux)))
}

// guard refuses DNS-rebinding (a Host that is not this machine) and
// requests another web site makes through the user's browser, and sets the
// headers every response carries.
func guard(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed[r.Host] || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "script-src 'self'; style-src 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// recoverer turns a panic in a handler into a logged 500.
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.cfg.Log.Printf("panic serving %s: %v\n%s", r.URL.Path, v, debug.Stack())
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Run serves on 127.0.0.1:port in the foreground until ctx ends. It prints
// the address it listens on to out.
func Run(ctx context.Context, port int, out io.Writer, cfg Config) error {
	s, err := New(cfg)
	if err != nil {
		return err
	}
	ln, err := listen(port)
	if err != nil {
		return err
	}
	return s.serve(ctx, ln, out)
}

// listen binds 127.0.0.1:port. A port another program holds is E_CONFLICT
// with a next step naming --port.
func listen(port int) (net.Listener, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return nil, &domain.Error{
				Code:    domain.ErrConflict,
				Message: fmt.Sprintf("port %d is in use by another program", port),
				Next:    "prep serve start --port <other port>",
			}
		}
		return nil, fmt.Errorf("port %d: %w", port, err)
	}
	return ln, nil
}

// serve serves on ln until ctx ends, then shuts down: open connections get
// a deadline, after which they are closed.
func (s *Server) serve(ctx context.Context, ln net.Listener, out io.Writer) error {
	port := ln.Addr().(*net.TCPAddr).Port
	srv := &http.Server{Handler: s.Handler(port), ReadHeaderTimeout: 10 * time.Second, ErrorLog: s.cfg.Log}
	srv.RegisterOnShutdown(s.closeStreams)
	fmt.Fprintf(out, "prep serve: http://127.0.0.1:%d/\n", port)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		_ = srv.Close()
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// shutdownGrace is how long open responses (streams) get to end on shutdown.
const shutdownGrace = time.Second

// BuildID identifies this build: a hash of the executable, so development
// builds with one version string still differ. Without a readable
// executable it is "dev".
func BuildID() string {
	exe, err := os.Executable()
	if err != nil {
		return "dev"
	}
	f, err := os.Open(exe)
	if err != nil {
		return "dev"
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "dev"
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
