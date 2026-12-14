- 2026-12-14T15:03:14Z claude-code: orchestrate: impl sonnet (ordinary multi-file fix), check sonnet, direct mode B=3893b0266d1adf680d6cd19117e54156590e63e3

- 2026-12-14T15:04:49Z claude-code: Implemented, ready for check: Replaced `syscall.Getsid` with `unix.Getsid` (golang.org/x/sys/unix) in `internal/serve/lifecycle_test.go`, and added a step to `.github/workflows/ci.yml` and `release.yml` that points HOME, XDG_STATE_HOME and XDG_CONFIG_HOME at a `mktemp -d` directory before vet and test. Nothing is committed.
