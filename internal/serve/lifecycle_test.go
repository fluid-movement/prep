//go:build unix

package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/flock"
	"github.com/fluid-movement/prep/internal/projects"
	"golang.org/x/sys/unix"
)

// The lifecycle tests run daemons as child processes of the test binary: it
// re-executes itself in the role named by its first argument (helperMain).
// Every daemon lives in a temporary state directory and the tests stop what
// they start.

const helperEnvDir = "SERVETEST_DIR"

func noProjects() ([]projects.Project, error) { return nil, nil }

// helperMain runs the test binary as a helper when its first argument names
// a role, and reports whether it did.
func helperMain() bool {
	if len(os.Args) < 2 {
		return false
	}
	dir := os.Getenv(helperEnvDir)
	switch os.Args[1] {
	case "helper-daemon": // the real daemon: helper-daemon <port>
		port, _ := strconv.Atoi(os.Args[2])
		appendLine(dir, "children.txt", strconv.Itoa(os.Getpid()))
		wd, _ := os.Getwd()
		sid, _ := unix.Getsid(0)
		var env []string
		for _, kv := range os.Environ() {
			if strings.HasPrefix(kv, "PREP_") || strings.HasPrefix(kv, "KEEP_") {
				env = append(env, strings.SplitN(kv, "=", 2)[0])
			}
		}
		appendLine(dir, "child-env.txt", fmt.Sprintf("cwd=%s sid=%d env=%s", wd, sid, strings.Join(env, ",")))
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		err := RunDaemon(ctx, DaemonConfig{Dir: dir, Port: port, Out: os.Stdout, Server: Config{Projects: noProjects, Version: "test", Build: os.Getenv("SERVETEST_BUILD")}})
		if err != nil {
			fmt.Fprintln(os.Stderr, "daemon:", err)
		}
		os.Exit(ChildExit(err))
	case "helper-fake": // a fake daemon: helper-fake <build> <mode: ok|hung|stubborn> [port]
		runFake(dir, os.Args[2], os.Args[3])
		return true
	}
	return false
}

func appendLine(dir, name, line string) {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		fmt.Fprintln(f, line)
		f.Close()
	}
}

// runFake holds the lock, answers /_prep/status as build (hung: never
// answers; stubborn: also ignores SIGTERM), writes serve.json and prints
// "ready".
func runFake(dir, build, mode string) {
	f, err := os.OpenFile(filepath.Join(dir, lockName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		os.Exit(1)
	}
	if _, ok, err := flock.TryLock(f); err != nil || !ok {
		os.Exit(1)
	}
	if mode == "stubborn" || mode == "hung" {
		signal.Ignore(syscall.SIGTERM)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	mux := http.NewServeMux()
	mux.HandleFunc("/_prep/status", func(w http.ResponseWriter, r *http.Request) {
		if mode == "hung" {
			time.Sleep(time.Hour)
		}
		_ = json.NewEncoder(w).Encode(statusReply{PID: os.Getpid(), Version: "fake", Build: build})
	})
	go http.Serve(ln, mux)
	if err := writeInfo(filepath.Join(dir, infoName), Info{PID: os.Getpid(), Port: port, Version: "fake", Build: build, Started: time.Now()}); err != nil {
		os.Exit(1)
	}
	fmt.Println("ready")
	time.Sleep(time.Hour)
}

// startFake starts a fake daemon and returns its pid.
func startFake(t *testing.T, dir, build, mode string) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "helper-fake", build, mode)
	cmd.Env = append(os.Environ(), helperEnvDir+"="+dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	reaped := make(chan struct{})
	go func() { _ = cmd.Wait(); close(reaped) }() // a dead child is a zombie until reaped
	t.Cleanup(func() { _ = cmd.Process.Kill(); <-reaped })
	line := make([]byte, 6)
	if _, err := io.ReadFull(out, line); err != nil || string(line) != "ready\n" {
		t.Fatalf("fake daemon did not start: %q %v", line, err)
	}
	return cmd.Process.Pid
}

// controller is a Controller whose daemon is this test binary.
func controller(t *testing.T) (*Controller, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "prep")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	c := &Controller{
		Dir:           dir,
		Exe:           os.Args[0],
		Version:       "test",
		Build:         "build-a",
		Err:           io.Discard,
		ChildArgs:     func(port int) []string { return []string{"helper-daemon", strconv.Itoa(port)} },
		ExtraEnv:      []string{helperEnvDir + "=" + dir, "SERVETEST_BUILD=build-a"},
		StartWait:     5 * time.Second,
		StopWait:      2 * time.Second,
		StatusTimeout: 300 * time.Millisecond,
	}
	t.Cleanup(func() { _, _ = c.Stop() })
	return c, dir
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func waitDead(t *testing.T, pid int) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if !alive(pid) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("process %d is still alive", pid)
}

func lockFree(t *testing.T, dir string) bool {
	t.Helper()
	c := &Controller{Dir: dir}
	held, err := c.held()
	if err != nil {
		t.Fatal(err)
	}
	return !held
}

// The daemon takes the lock before it does anything else: a held lock means
// no bind, no serve.json and an untouched log.
func TestDaemonTakesTheLockFirst(t *testing.T) {
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, lockName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, ok, err := flock.TryLock(f); err != nil || !ok {
		t.Fatal("test could not take the lock", err)
	}
	logPath := filepath.Join(dir, logName)
	if err := os.WriteFile(logPath, []byte("the winner's log\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	err = RunDaemon(context.Background(), DaemonConfig{Dir: dir, Port: port, Server: Config{Projects: noProjects}})
	if !errors.Is(err, ErrLockHeld) {
		t.Fatalf("err = %v, want ErrLockHeld", err)
	}
	if _, err := os.Stat(filepath.Join(dir, infoName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve.json written without the lock: %v", err)
	}
	if got, _ := os.ReadFile(logPath); string(got) != "the winner's log\n" {
		t.Fatalf("log touched without the lock: %q", got)
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("port bound without the lock: %v", err)
	}
	ln.Close()
}

func TestDaemonWritesInfoWhileItHoldsTheLock(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, logName)
	if err := os.WriteFile(logPath, []byte("old run\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, infoName)
	if err := os.WriteFile(stale, []byte(`{"pid":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- RunDaemon(ctx, DaemonConfig{Dir: dir, Port: 0, Server: Config{Projects: noProjects, Version: "v-test", Build: "b-test"}})
	}()
	c := &Controller{Dir: dir, Build: "b-test"}
	var info Info
	for i := 0; ; i++ {
		var err error
		if info, err = c.readInfo(); err == nil && info.PID == os.Getpid() {
			break
		}
		if i > 500 {
			t.Fatal("serve.json never named the daemon")
		}
		time.Sleep(10 * time.Millisecond)
	}
	st, err := os.Stat(stale)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("serve.json mode: %v %v", st, err)
	}
	if info.Port == 0 || info.Version != "v-test" || info.Build != "b-test" || info.Started.IsZero() {
		t.Fatalf("info = %+v", info)
	}
	if got, _ := os.ReadFile(logPath); len(got) != 0 {
		t.Fatalf("log not truncated after taking the lock: %q", got)
	}
	if lockFree(t, dir) {
		t.Fatal("the daemon does not hold the lock")
	}
	resp, err := http.Get(info.URL() + "_prep/status")
	if err != nil {
		t.Fatal(err)
	}
	var r statusReply
	_ = json.NewDecoder(resp.Body).Decode(&r)
	resp.Body.Close()
	if r.PID != os.Getpid() || r.Build != "b-test" || r.Version != "v-test" {
		t.Fatalf("status = %+v", r)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve.json left after shutdown: %v", err)
	}
	if !lockFree(t, dir) {
		t.Fatal("the lock is still held after shutdown")
	}
}

func TestDaemonPortInUseIsAConflict(t *testing.T) {
	dir := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	err = RunDaemon(context.Background(), DaemonConfig{Dir: dir, Port: port, Server: Config{Projects: noProjects}})
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != domain.ErrConflict || !strings.Contains(de.Next, "--port") {
		t.Fatalf("err = %v", err)
	}
	if ChildExit(err) != 3 || ChildExit(ErrLockHeld) != 0 || ChildExit(nil) != 0 || ChildExit(io.EOF) != 1 {
		t.Fatal("child exit codes")
	}
	if _, err := os.Stat(filepath.Join(dir, infoName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve.json written without a port: %v", err)
	}
	if !lockFree(t, dir) {
		t.Fatal("lock held after failing to bind")
	}
}

func TestStartSpawnsADetachedDaemon(t *testing.T) {
	t.Setenv("PREP_PROJECT", "some-project")
	t.Setenv("PREP_ACTOR", "agent")
	t.Setenv("KEEP_ME", "1")
	c, dir := controller(t)
	port := freePort(t)
	url, already, err := c.Start(port)
	if err != nil || already {
		t.Fatalf("Start = %q %v %v", url, already, err)
	}
	if want := "http://127.0.0.1:" + strconv.Itoa(port) + "/"; url != want {
		t.Fatalf("url = %q, want %q", url, want)
	}
	resp, err := http.Get(url + "_prep/status")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	st, err := c.Status()
	if err != nil || !st.Running || !st.BuildMatch || st.Info.Port != port || st.Info.PID == os.Getpid() {
		t.Fatalf("status = %+v %v", st, err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "child-env.txt"))
	line := strings.TrimSpace(string(data))
	sid, _ := unix.Getsid(0)
	if !strings.Contains(line, "cwd=/ ") || strings.Contains(line, "sid="+strconv.Itoa(sid)+" ") {
		t.Fatalf("the daemon is not detached into its own session in /: %s", line)
	}
	if strings.Contains(line, "PREP_") || !strings.Contains(line, "KEEP_ME") {
		t.Fatalf("daemon environment: %s", line)
	}
	if got, err := os.ReadFile(filepath.Join(dir, logName)); err != nil || !strings.Contains(string(got), url) {
		t.Fatalf("serve.log = %q %v", got, err)
	}
}

func TestDaemonEnvDropsPrepVariables(t *testing.T) {
	got := daemonEnv([]string{"PATH=/bin", "PREP_ROOT=/x", "PREPARE=1", "PREP_TEST_NOW=2026", "HOME=/h"})
	if strings.Join(got, " ") != "PATH=/bin PREPARE=1 HOME=/h" {
		t.Fatalf("env = %v", got)
	}
}

func TestConcurrentStartsLeaveOneDaemon(t *testing.T) {
	c, dir := controller(t)
	c2 := *c
	port := freePort(t)
	type result struct {
		url string
		err error
	}
	res := make(chan result, 2)
	for _, ctl := range []*Controller{c, &c2} {
		go func() {
			url, _, err := ctl.Start(port)
			res <- result{url, err}
		}()
	}
	for range 2 {
		if r := <-res; r.err != nil || !strings.HasSuffix(r.url, ":"+strconv.Itoa(port)+"/") {
			t.Fatalf("start: %+v", r)
		}
	}
	st, err := c.Status()
	if err != nil || !st.Running {
		t.Fatalf("status = %+v %v", st, err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "children.txt"))
	for _, f := range strings.Fields(string(data)) {
		pid, _ := strconv.Atoi(f)
		if pid != st.Info.PID {
			waitDead(t, pid)
		}
	}
	if !alive(st.Info.PID) {
		t.Fatal("the daemon died")
	}
}

func TestStartKeepsADaemonOfTheSameBuildAndPort(t *testing.T) {
	c, dir := controller(t)
	pid := startFake(t, dir, "build-a", "ok")
	in, err := c.readInfo()
	if err != nil {
		t.Fatal(err)
	}
	url, already, err := c.Start(in.Port)
	if err != nil || !already || url != in.URL() {
		t.Fatalf("Start = %q %v %v", url, already, err)
	}
	if !alive(pid) {
		t.Fatal("the running daemon was stopped")
	}
	if _, err := os.Stat(filepath.Join(dir, "children.txt")); err == nil {
		t.Fatal("a second daemon was started")
	}
}

func TestStartReplacesADaemonThatDiffers(t *testing.T) {
	for name, tc := range map[string]struct {
		build, mode string
		samePort    bool
	}{
		"another build": {"build-b", "ok", true},
		"another port":  {"build-a", "ok", false},
		"hung":          {"build-a", "hung", true},
	} {
		t.Run(name, func(t *testing.T) {
			c, dir := controller(t)
			old := startFake(t, dir, tc.build, tc.mode)
			in, _ := c.readInfo()
			port := freePort(t)
			if tc.samePort {
				port = in.Port
			}
			if tc.mode == "hung" {
				// The hung daemon is the one on a port; free it for the new one.
				c.StopWait = 200 * time.Millisecond
			}
			url, already, err := c.Start(port)
			if err != nil || already {
				t.Fatalf("Start = %q %v %v", url, already, err)
			}
			waitDead(t, old)
			st, err := c.Status()
			if err != nil || !st.Running || st.Info.PID == old || st.Info.Port != port || st.Info.Build == "" {
				t.Fatalf("status = %+v %v", st, err)
			}
		})
	}
}

func TestRestartDoesNothingWithNoDaemon(t *testing.T) {
	c, dir := controller(t)
	url, restarted, err := c.Restart()
	if err != nil || restarted || url != "" {
		t.Fatalf("Restart = %q %v %v, want nothing", url, restarted, err)
	}
	for _, name := range []string{infoName, logName, "children.txt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s exists: restart started a daemon", name)
		}
	}
}

func TestRestartReplacesADaemonOfAnotherBuild(t *testing.T) {
	c, dir := controller(t)
	old := startFake(t, dir, "build-b", "ok")
	in, _ := c.readInfo()
	url, restarted, err := c.Restart()
	if err != nil || !restarted {
		t.Fatalf("Restart = %q %v %v", url, restarted, err)
	}
	waitDead(t, old)
	st, err := c.Status()
	if err != nil || !st.Running || st.Info.PID == old || st.Info.Port != in.Port || st.Info.Build != "build-a" || url != in.URL() {
		t.Fatalf("status = %+v %v, url %s", st, err, url)
	}
	t.Cleanup(func() { _, _ = c.Stop() })
}

func TestStartPortTakenByAnotherProgram(t *testing.T) {
	c, dir := controller(t)
	var tail bytes.Buffer
	c.Err = &tail
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	_, _, err = c.Start(port)
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != domain.ErrConflict || !strings.Contains(de.Next, "--port") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(tail.String(), "in use by another program") {
		t.Fatalf("log tail not printed: %q", tail.String())
	}
	if !lockFree(t, dir) {
		t.Fatal("a daemon is left running")
	}
}

func TestStartFailsWhenTheChildDoesNotReport(t *testing.T) {
	c, _ := controller(t)
	c.StartWait = 300 * time.Millisecond
	c.ChildArgs = func(int) []string { return []string{"-test.run=^$", "-test.timeout=30s"} } // exits 0 with no daemon
	_, _, err := c.Start(freePort(t))
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != domain.ErrIO {
		t.Fatalf("err = %v", err)
	}
}

func TestStopEndsADaemonThatIgnoresSIGTERM(t *testing.T) {
	c, dir := controller(t)
	c.StopWait = 300 * time.Millisecond
	pid := startFake(t, dir, "build-a", "stubborn")
	began := time.Now()
	stopped, err := c.Stop()
	if err != nil || !stopped {
		t.Fatalf("Stop = %v %v", stopped, err)
	}
	if time.Since(began) < c.StopWait {
		t.Fatal("stop did not wait for the daemon to obey SIGTERM")
	}
	waitDead(t, pid)
	if !lockFree(t, dir) {
		t.Fatal("lock still held")
	}
	if _, err := os.Stat(filepath.Join(dir, infoName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("serve.json left behind: %v", err)
	}
}

func TestStopEndsARealDaemonGracefully(t *testing.T) {
	c, dir := controller(t)
	if _, _, err := c.Start(freePort(t)); err != nil {
		t.Fatal(err)
	}
	st, _ := c.Status()
	began := time.Now()
	if stopped, err := c.Stop(); err != nil || !stopped {
		t.Fatalf("Stop = %v %v", stopped, err)
	}
	if time.Since(began) > c.StopWait {
		t.Fatal("the daemon did not end on SIGTERM")
	}
	waitDead(t, st.Info.PID)
	if !lockFree(t, dir) {
		t.Fatal("lock still held")
	}
}

// serve.json is valid only while the lock is held: a file left by a killed
// daemon never gets its pid signalled.
func TestStopIgnoresAStaleInfoFile(t *testing.T) {
	c, dir := controller(t)
	bystander := exec.Command("sleep", "30")
	if err := bystander.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bystander.Process.Kill(); _ = bystander.Wait() }()
	if err := writeInfo(filepath.Join(dir, infoName), Info{PID: bystander.Process.Pid, Port: 1}); err != nil {
		t.Fatal(err)
	}
	if stopped, err := c.Stop(); err != nil || stopped {
		t.Fatalf("Stop = %v %v", stopped, err)
	}
	if !alive(bystander.Process.Pid) {
		t.Fatal("Stop signalled the pid of a stale serve.json")
	}
	if st, err := c.Status(); err != nil || st.Running {
		t.Fatalf("status = %+v %v", st, err)
	}
}

func TestStatusAndOpen(t *testing.T) {
	c, dir := controller(t)
	if _, _, err := c.Open(); err == nil {
		t.Fatal("open succeeded without a daemon")
	} else {
		var de *domain.Error
		if !errors.As(err, &de) || de.Code != domain.ErrNotFound || de.Next != "prep serve start" {
			t.Fatalf("err = %v", err)
		}
	}
	startFake(t, dir, "build-b", "ok")
	st, err := c.Status()
	if err != nil || !st.Running || st.BuildMatch || st.Info.Version != "fake" {
		t.Fatalf("status = %+v %v", st, err)
	}
	var opened string
	c.Opener = func(url string) (bool, error) { opened = url; return true, nil }
	url, ok, err := c.Open()
	if err != nil || !ok || url != st.Info.URL() || opened != url {
		t.Fatalf("Open = %q %v %v (opened %q)", url, ok, err, opened)
	}
}

func TestOpenUsesTheSystemOpenerWithoutWaiting(t *testing.T) {
	c, dir := controller(t)
	startFake(t, dir, "build-a", "ok")
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	url, ok, err := c.Open()
	if err != nil || ok || url == "" {
		t.Fatalf("without an opener: %q %v %v", url, ok, err)
	}
	out := filepath.Join(bin, "got")
	script := "#!/bin/sh\necho \"$1\" > " + out + "\nsleep 5\n"
	if err := os.WriteFile(filepath.Join(bin, "open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	url, ok, err = c.Open()
	if err != nil || !ok {
		t.Fatalf("Open = %q %v %v", url, ok, err)
	}
	if time.Since(began) > 2*time.Second {
		t.Fatal("Open waited for the opener")
	}
	for i := 0; i < 200; i++ {
		if got, _ := os.ReadFile(out); strings.TrimSpace(string(got)) == url {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the opener did not get the URL")
}
