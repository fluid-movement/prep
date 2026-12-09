package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/flock"
)

// exitConflict is the exit code of a daemon that could not bind its port
// (the CLI's E_CONFLICT code).
const exitConflict = 3

// ChildExit is the exit code a `prep serve run` process ends with for err:
// 0 when it lost the lock to another daemon (nothing to report), 3 for a
// port another program holds, 1 otherwise.
func ChildExit(err error) int {
	var de *domain.Error
	switch {
	case err == nil, errors.Is(err, ErrLockHeld):
		return 0
	case errors.As(err, &de) && de.Code == domain.ErrConflict:
		return exitConflict
	}
	return 1
}

// Controller starts, stops and inspects the one daemon of a state directory.
// The zero values of the optional fields are the production settings.
type Controller struct {
	// Dir is the state directory (projects.StateDir()).
	Dir string
	// Exe is the executable to start as the daemon; default this one.
	Exe string
	// Version and Build identify this binary; Build defaults to BuildID().
	Version string
	Build   string
	// Err receives the daemon's log tail when a start fails.
	Err io.Writer

	// ChildArgs are the daemon's arguments for a port; default
	// serve run --port N.
	ChildArgs func(port int) []string
	// ExtraEnv is added to the daemon's environment (tests).
	ExtraEnv []string
	// Opener opens a URL without waiting and reports whether it could;
	// default open or xdg-open from PATH.
	Opener func(url string) (bool, error)

	StartWait     time.Duration // default 3 s
	StopWait      time.Duration // default 3 s
	StatusTimeout time.Duration // default 1 s
}

func durOr(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

func (c *Controller) build() string {
	if c.Build != "" {
		return c.Build
	}
	return BuildID()
}

func (c *Controller) path(name string) string { return filepath.Join(c.Dir, name) }

// Status is what is known about the daemon.
type Status struct {
	Running bool
	// Info is serve.json; zero when the daemon holds the lock but has not
	// written it yet.
	Info Info
	// BuildMatch is whether the daemon runs this binary's build.
	BuildMatch bool
}

// held reports whether a daemon holds the lock. It takes the lock for an
// instant when none does.
func (c *Controller) held() (bool, error) {
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return false, err
	}
	f, err := os.OpenFile(c.path(lockName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return false, err
	}
	defer f.Close()
	unlock, ok, err := flock.TryLock(f)
	if err != nil {
		return false, err
	}
	if ok {
		_ = unlock()
	}
	return !ok, nil
}

func (c *Controller) readInfo() (Info, error) {
	var in Info
	data, err := os.ReadFile(c.path(infoName))
	if err != nil {
		return in, err
	}
	err = json.Unmarshal(data, &in)
	return in, err
}

// Status reports the daemon. serve.json counts only while the lock is held.
func (c *Controller) Status() (Status, error) {
	held, err := c.held()
	if err != nil || !held {
		return Status{}, err
	}
	st := Status{Running: true}
	if in, err := c.readInfo(); err == nil {
		st.Info = in
		st.BuildMatch = in.Build == c.build()
	}
	return st, nil
}

// Start makes sure a daemon of this build listens on port. already is true
// when one did. A daemon of another build, on another port or that does not
// answer is stopped and replaced.
func (c *Controller) Start(port int) (url string, already bool, err error) {
	for {
		held, err := c.held()
		if err != nil {
			return "", false, err
		}
		if !held {
			break
		}
		in, err := c.infoWait(durOr(c.StartWait, 3*time.Second))
		if err == nil && in.Port == port && in.Build == c.build() && c.answers(in) {
			return in.URL(), true, nil
		}
		if _, err := c.Stop(); err != nil {
			return "", false, err
		}
	}
	url, err = c.spawn(port)
	return url, false, err
}

// infoWait reads serve.json, waiting up to wait for a daemon that holds the
// lock and has not written it yet.
func (c *Controller) infoWait(wait time.Duration) (Info, error) {
	deadline := time.Now().Add(wait)
	for {
		in, err := c.readInfo()
		if err == nil && in.PID > 0 {
			return in, nil
		}
		if time.Now().After(deadline) {
			return Info{}, errors.New("the daemon holds the lock but has not written " + infoName)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// answers asks the daemon's /_prep/status within the timeout and checks it
// is the process serve.json names.
func (c *Controller) answers(in Info) bool {
	client := http.Client{Timeout: durOr(c.StatusTimeout, time.Second)}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(in.Port) + "/_prep/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var r statusReply
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&r) != nil {
		return false
	}
	return r.PID == in.PID && r.Build == in.Build
}

// daemonEnv is the environment the daemon starts with: this one without the
// PREP_* variables that select a project, an actor or test seams for a
// command, which the daemon, serving every project, must not inherit.
func daemonEnv(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		if !strings.HasPrefix(kv, "PREP_") {
			out = append(out, kv)
		}
	}
	return out
}

// spawn starts the daemon detached and waits until serve.json names its
// pid, it exits, or StartWait passes.
func (c *Controller) spawn(port int) (string, error) {
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return "", err
	}
	exe := c.Exe
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return "", err
		}
	}
	args := []string{"serve", "run", "--port", strconv.Itoa(port)}
	if c.ChildArgs != nil {
		args = c.ChildArgs(port)
	}
	// The log is appended to here and truncated by the daemon once it holds
	// the lock, so a start that loses the race cannot wipe the winner's log.
	logFile, err := os.OpenFile(c.path(logName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	defer logFile.Close()
	cmd := exec.Command(exe, args...)
	cmd.Dir = string(filepath.Separator)
	cmd.Env = append(daemonEnv(os.Environ()), c.ExtraEnv...)
	cmd.Stdin = nil
	cmd.Stdout, cmd.Stderr = logFile, logFile
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	exited := make(chan int, 1)
	go func() {
		_ = cmd.Wait()
		exited <- cmd.ProcessState.ExitCode()
	}()
	timeout := time.After(durOr(c.StartWait, 3*time.Second))
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case code := <-exited:
			// The child may have written serve.json just before exiting
			// normally; that daemon is another one.
			return c.afterExit(port, code)
		case <-timeout:
			c.printLog()
			return "", &domain.Error{Code: domain.ErrIO, Message: fmt.Sprintf("the daemon did not report within %s; log: %s", durOr(c.StartWait, 3*time.Second), c.path(logName))}
		case <-tick.C:
			if in, err := c.readInfo(); err == nil && in.PID == cmd.Process.Pid {
				return in.URL(), nil
			}
		}
	}
}

// afterExit decides a start whose child exited. Exit 0 means it lost the
// lock to a concurrent start, whose daemon is then the answer.
func (c *Controller) afterExit(port, code int) (string, error) {
	if code == 0 {
		if in, err := c.infoWait(durOr(c.StartWait, 3*time.Second)); err == nil {
			return in.URL(), nil
		}
	}
	c.printLog()
	if code == exitConflict {
		return "", &domain.Error{
			Code:    domain.ErrConflict,
			Message: fmt.Sprintf("port %d is in use by another program", port),
			Next:    "prep serve start --port <other port>",
		}
	}
	return "", &domain.Error{Code: domain.ErrIO, Message: fmt.Sprintf("the daemon exited with status %d; log: %s", code, c.path(logName))}
}

func (c *Controller) printLog() {
	if c.Err == nil {
		return
	}
	data, err := os.ReadFile(c.path(logName))
	if err != nil || len(data) == 0 {
		return
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}
	fmt.Fprintf(c.Err, "serve.log:\n  %s\n", strings.Join(lines, "\n  "))
}

// Stop ends the daemon: SIGTERM to the pid in serve.json, then SIGKILL when
// the lock is still held after StopWait. It reports false when none ran.
func (c *Controller) Stop() (stopped bool, err error) {
	held, err := c.held()
	if err != nil || !held {
		return false, err
	}
	in, err := c.infoWait(durOr(c.StartWait, 3*time.Second))
	if err != nil {
		return false, &domain.Error{Code: domain.ErrIO, Message: err.Error(), Next: "end the process holding " + c.path(lockName)}
	}
	wait := durOr(c.StopWait, 3*time.Second)
	if err := terminate(in.PID); err != nil && !c.released() {
		return false, err
	}
	if !c.waitFree(wait) {
		if err := kill(in.PID); err != nil && !c.released() {
			return false, err
		}
		if !c.waitFree(wait) {
			return false, &domain.Error{Code: domain.ErrIO, Message: fmt.Sprintf("daemon %d still holds %s after SIGKILL", in.PID, c.path(lockName))}
		}
	}
	// A killed daemon leaves its file behind.
	if err := os.Remove(c.path(infoName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return true, err
	}
	return true, nil
}

func (c *Controller) released() bool {
	held, err := c.held()
	return err == nil && !held
}

// waitFree waits up to wait for the lock to be free.
func (c *Controller) waitFree(wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		if c.released() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Restart replaces the running daemon with this build on the port it
// listens on, so open pages and the URL keep working. With no daemon running
// it does nothing: nothing but prep serve starts one. restarted is false in
// that case.
func (c *Controller) Restart() (url string, restarted bool, err error) {
	if _, err := os.Stat(c.path(lockName)); errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	held, err := c.held()
	if err != nil || !held {
		return "", false, err
	}
	in, err := c.infoWait(durOr(c.StartWait, 3*time.Second))
	if err != nil {
		return "", false, &domain.Error{Code: domain.ErrIO, Message: err.Error(), Next: "prep serve stop, then prep serve start"}
	}
	if _, err := c.Stop(); err != nil {
		return "", false, err
	}
	url, _, err = c.Start(in.Port)
	return url, err == nil, err
}

// Open opens the overview in the default browser. It reports the URL and
// whether a browser was started; with no opener the caller prints the URL.
// With no daemon running it is E_NOT_FOUND.
func (c *Controller) Open() (url string, opened bool, err error) {
	st, err := c.Status()
	if err != nil {
		return "", false, err
	}
	if !st.Running || st.Info.Port == 0 {
		return "", false, &domain.Error{Code: domain.ErrNotFound, Message: "prep serve is not running", Next: "prep serve start"}
	}
	opener := c.Opener
	if opener == nil {
		opener = openURL
	}
	opened, err = opener(st.Info.URL())
	return st.Info.URL(), opened, err
}

// openURL starts the platform's opener on url without waiting for it; false
// when there is none.
func openURL(url string) (bool, error) {
	for _, name := range []string{"open", "xdg-open"} {
		p, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		cmd := exec.Command(p, url)
		if err := cmd.Start(); err != nil {
			return false, err
		}
		go func() { _ = cmd.Wait() }() // reap it; the command does not wait
		return true, nil
	}
	return false, nil
}
