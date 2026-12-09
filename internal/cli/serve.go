package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/projects"
	"github.com/fluid-movement/prep/internal/serve"
)

const serveUsage = "serve start [--port N] | stop | status | open | restart --if-running  web UI: start the background server (default port 9239; one per user), stop it, show its status and URL, open it in the browser, or replace a running one with this build; works in any directory"

// cmdServe is `prep serve`. Main dispatches it before project resolution:
// the daemon serves every registered project, and none of its commands needs
// the current directory to be one. Nothing but `prep serve start` starts a
// daemon; bare `prep serve` lists the subcommands.
// serveHelp is what bare `prep serve` prints.
const serveHelp = `prep serve: the local web UI for every prep project on this machine

  prep serve start [--port N]      start the background server (default port 9239; one per user)
  prep serve stop                  stop it
  prep serve status [--json]       show whether it runs, its URL, pid, version and build
  prep serve open                  open it in the browser
  prep serve restart --if-running  replace a running server with this build; none running: do nothing
`

func cmdServe(a *app, args []string) error {
	if !serve.Supported {
		return &domain.Error{Code: domain.ErrIO, Message: "prep serve is not supported on Windows"}
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		a.printf("%s", serveHelp)
		return nil
	}
	sub, rest := "", args
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		sub, rest = args[0], args[1:]
	}
	fs := flag.NewFlagSet("serve "+sub, flag.ContinueOnError)
	port := serve.DefaultPort
	if sub == "start" || sub == "run" {
		fs.IntVar(&port, "port", serve.DefaultPort, "port to listen on, on 127.0.0.1")
	}
	ifRunning := false
	if sub == "restart" {
		fs.BoolVar(&ifRunning, "if-running", false, "restart only a daemon that is running; with none, do nothing")
	}
	pos, err := parse(fs, rest)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usageErr("serve %s: unexpected argument %q", sub, pos[0])
	}
	if port < 0 || port > 65535 || (port == 0 && sub == "start") {
		return usageErr("serve: --port %d is not a port", port)
	}
	dir, err := projects.StateDir()
	if err != nil {
		return err
	}
	ctl := &serve.Controller{Dir: dir, Version: Version, Err: a.errw}
	switch sub {
	case "start":
		return a.serveStart(ctl, port)
	case "run":
		return a.serveRun(dir, port)
	case "stop":
		return a.serveStop(ctl)
	case "status":
		return a.serveStatus(ctl)
	case "open":
		return a.serveOpen(ctl)
	case "restart":
		if !ifRunning {
			return usageErr("serve restart: needs --if-running; only prep serve start starts a daemon")
		}
		return a.serveRestart(ctl)
	}
	return usageErr("serve: unknown subcommand %q; run prep serve to list them", sub)
}

func (a *app) serveStart(ctl *serve.Controller, port int) error {
	url, already, err := ctl.Start(port)
	if err != nil {
		return err
	}
	if a.json {
		a.emit(map[string]any{"running": true, "already_running": already, "url": url})
		return nil
	}
	if already {
		a.printf("prep serve: already running at %s\n", url)
	} else {
		a.printf("prep serve: %s\n", url)
	}
	return nil
}

// serveRun is the hidden daemon itself, also the foreground development
// entry point.
func (a *app) serveRun(dir string, port int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := serve.RunDaemon(ctx, serve.DaemonConfig{
		Dir:  dir,
		Port: port,
		Out:  a.out,
		Server: serve.Config{
			Version: Version,
			Log:     log.New(a.errw, "prep serve: ", log.LstdFlags),
		},
	})
	if errors.Is(err, serve.ErrLockHeld) {
		fmt.Fprintln(a.errw, "prep serve: another daemon is running; exiting")
		return nil
	}
	return err
}

func (a *app) serveStop(ctl *serve.Controller) error {
	stopped, err := ctl.Stop()
	if err != nil {
		return err
	}
	if a.json {
		a.emit(map[string]any{"stopped": stopped})
		return nil
	}
	if stopped {
		a.printf("prep serve: stopped\n")
	} else {
		a.printf("prep serve: not running\n")
	}
	return nil
}

func (a *app) serveStatus(ctl *serve.Controller) error {
	st, err := ctl.Status()
	if err != nil {
		return err
	}
	in := st.Info
	if a.json {
		out := map[string]any{"running": st.Running}
		if st.Running && in.Port != 0 {
			out["url"] = in.URL()
			out["pid"] = in.PID
			out["port"] = in.Port
			out["version"] = in.Version
			out["build"] = in.Build
			out["build_match"] = st.BuildMatch
			out["started"] = in.Started
		}
		a.emit(out)
		return nil
	}
	switch {
	case !st.Running:
		a.printf("prep serve: not running\n")
	case in.Port == 0:
		a.printf("prep serve: running, starting up\n")
	default:
		match := "yes"
		if !st.BuildMatch {
			match = "no; run prep serve start to restart it on this build"
		}
		a.printf("prep serve: running at %s\n  pid %d, version %s, build %s\n  build matches this prep: %s\n", in.URL(), in.PID, in.Version, in.Build, match)
	}
	return nil
}

// serveRestart replaces a running daemon with this build; prep update and
// just install run it from the new binary, quietly when none runs.
func (a *app) serveRestart(ctl *serve.Controller) error {
	url, restarted, err := ctl.Restart()
	if err != nil {
		return err
	}
	if a.json {
		a.emit(map[string]any{"restarted": restarted, "url": url})
		return nil
	}
	if restarted {
		a.printf("prep serve: restarted at %s\n", url)
	}
	return nil
}

func (a *app) serveOpen(ctl *serve.Controller) error {
	url, opened, err := ctl.Open()
	if err != nil {
		return err
	}
	if a.json {
		a.emit(map[string]any{"url": url, "opened": opened})
		return nil
	}
	if opened {
		a.printf("prep serve: opening %s\n", url)
	} else {
		a.printf("prep serve: no browser opener found; open %s\n", url)
	}
	return nil
}
