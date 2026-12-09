package cli

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fluid-movement/prep/internal/serve"
)

// cmdServe is the hidden `prep serve` command; it is not in the command
// table, so help does not list it. In this slice it has one subcommand: run,
// the web server in the foreground.
func cmdServe(a *app, args []string) error {
	if len(args) == 0 || args[0] != "run" {
		return usageErr("serve: usage: prep serve run [--port N]")
	}
	fs := flag.NewFlagSet("serve run", flag.ContinueOnError)
	port := fs.Int("port", serve.DefaultPort, "port to listen on, on 127.0.0.1")
	if rest, err := parse(fs, args[1:]); err != nil {
		return err
	} else if len(rest) > 0 {
		return usageErr("serve run: unexpected argument %q", rest[0])
	}
	if *port < 0 || *port > 65535 {
		return usageErr("serve run: --port %d is not a port", *port)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve.Run(ctx, *port, a.out, serve.Config{Log: log.New(a.errw, "prep serve: ", log.LstdFlags)})
}
