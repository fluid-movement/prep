package serve

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/fluid-movement/prep/internal/flock"
)

// The daemon is alive exactly while it holds an exclusive lock on serve.lock
// in the state directory; the kernel releases the lock when the process
// dies. serve.json says where it listens and is valid only while that lock
// is held. serve.log is its output.
const (
	lockName = "serve.lock"
	infoName = "serve.json"
	logName  = "serve.log"
)

// ErrLockHeld means another daemon holds the lock, so this one must not
// start. It is not a failure of the user's command.
var ErrLockHeld = errors.New("another prep serve daemon holds the lock")

// lockWait is how long a starting daemon keeps trying for a lock someone
// else only probes briefly (stop, status and start check it by taking it).
const lockWait = 400 * time.Millisecond

// Info is serve.json.
type Info struct {
	PID     int       `json:"pid"`
	Port    int       `json:"port"`
	Version string    `json:"version"`
	Build   string    `json:"build"`
	Started time.Time `json:"started"`
}

// URL is the overview's address.
func (i Info) URL() string { return "http://127.0.0.1:" + strconv.Itoa(i.Port) + "/" }

// DaemonConfig configures RunDaemon.
type DaemonConfig struct {
	// Dir is the state directory holding the lock, serve.json and serve.log.
	Dir  string
	Port int
	// Out receives the line naming the address; the daemon's log.
	Out io.Writer
	// Server configures the web server; Version and Build default to the
	// running binary's.
	Server Config
}

// RunDaemon is the daemon: it takes the lock (returning ErrLockHeld when it
// is not free), only then truncates the log, binds the port, writes
// serve.json, and serves until ctx ends. On the way out it removes
// serve.json and then releases the lock.
func RunDaemon(ctx context.Context, d DaemonConfig) error {
	if err := os.MkdirAll(d.Dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(d.Dir, lockName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	unlock, err := takeLock(f, lockWait)
	if err != nil {
		return err
	}
	defer unlock()

	// Everything below is the lock holder's alone.
	if err := os.Truncate(filepath.Join(d.Dir, logName), 0); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	infoPath := filepath.Join(d.Dir, infoName)
	// A killed predecessor left its file behind; nobody may signal its pid.
	if err := os.Remove(infoPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	cfg := d.Server
	if cfg.Build == "" {
		cfg.Build = BuildID()
	}
	s, err := New(cfg)
	if err != nil {
		return err
	}
	ln, err := listen(d.Port)
	if err != nil {
		return err
	}
	info := Info{PID: os.Getpid(), Port: ln.Addr().(*net.TCPAddr).Port, Version: cfg.Version, Build: cfg.Build, Started: time.Now().UTC().Truncate(time.Second)}
	if err := writeInfo(infoPath, info); err != nil {
		_ = ln.Close()
		return err
	}
	defer os.Remove(infoPath)
	out := d.Out
	if out == nil {
		out = io.Discard
	}
	return s.serve(ctx, ln, out)
}

// takeLock tries for the lock until wait has passed.
func takeLock(f *os.File, wait time.Duration) (func() error, error) {
	deadline := time.Now().Add(wait)
	for {
		unlock, ok, err := flock.TryLock(f)
		if err != nil {
			return nil, err
		}
		if ok {
			return unlock, nil
		}
		if time.Now().After(deadline) {
			return nil, ErrLockHeld
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// writeInfo writes serve.json atomically with mode 0600.
func writeInfo(path string, info Info) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), infoName+".*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(append(data, '\n'))
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(tmp.Name(), 0o600)); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// statusReply is /_prep/status: enough for prep serve to tell a daemon that
// answers and runs this build from one that does not.
type statusReply struct {
	PID     int    `json:"pid"`
	Version string `json:"version"`
	Build   string `json:"build"`
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(statusReply{PID: os.Getpid(), Version: s.cfg.Version, Build: s.cfg.Build})
}
