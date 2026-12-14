- 2026-12-14T14:07:17Z claude-code: orchestrate: impl opus (destructive file ops, cross-module contract), check sonnet, direct mode B=396a74edfa7d600ff7534f71451766c58e5df8b1

- 2026-12-14T14:14:04Z claude-code: Implemented, ready for check: Added `prep uninstall [--purge]` (internal/cli/uninstall.go, registered in cli.go). It stops the daemon, removes the harness integrations, purges state and config with --purge, then deletes the binary. Claude Code Remove now uninstalls prep@prep from every scope and keeps the marketplace while sibling plugins remain. Also updated the justfile, README, skill (synced) and docs/commands.md. Uncommitted in the main checkout.

- 2026-12-14T14:14:04Z claude-code: Problems: None blocking.
