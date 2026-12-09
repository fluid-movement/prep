# Web UI

[Documentation](../README.md#documentation)

`prep serve start` starts a web UI for every prep project on this machine; `prep serve` alone lists the serve commands. It runs as one background daemon per user, listens on `127.0.0.1` only and never writes in a project.

| Command | What it does |
| --- | --- |
| `prep serve start [--port N]` | Start the daemon (default port 9239) and print its URL. Does nothing when this build already runs on that port; replaces a daemon of another build, on another port or not answering. |
| `prep serve status [--json]` | Whether it runs, its URL, pid, version and whether its build matches this binary. |
| `prep serve open` | Open the overview in the default browser. |
| `prep serve stop` | Stop it. |
| `prep serve restart --if-running` | Replace a running daemon with this build on its port. Does nothing when none runs. `prep update` and `just install` run it. |

The commands work in any directory. Nothing else starts the daemon, hooks included.

After `prep update` or `just install`, a running daemon is restarted on the new build; if that fails, the update still succeeds and says how to start the daemon. After an upgrade by another tool (Homebrew, go install), open pages say that prep was updated and to run `prep serve start`. Open pages reload themselves when the daemon's build changes.

The daemon is alive exactly while it holds a lock on `$XDG_STATE_HOME/prep/serve.lock` (default `~/.local/state/prep`). `serve.json` there says where it listens, and `serve.log` is its output. If the port is used by another program, `prep serve start` fails; choose another with `--port`.

prep serve supports macOS and Linux, not Windows.
