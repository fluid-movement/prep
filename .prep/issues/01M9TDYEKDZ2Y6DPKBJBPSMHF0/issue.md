---
title: 'prep uninstall: a complete, reliable removal flow'
kind: code
tags:
  - install
  - integration
priority: high
---

There is no reliable complete uninstall. Today removal is split across `prep setup --remove <harness>` (integrations only) and `just uninstall` (deletes the binary, checkout only); `install.sh` has no uninstall.

Gaps found:
1. Claude Code `Remove` (internal/setup/claudecode/claudecode.go) removes the `prep` marketplace unconditionally, which uninstalls sibling plugins such as `token-ledger@prep`. Codex already keeps the marketplace when other plugins remain.
2. Claude Code removal only uses `--scope user`; project-scope installs are left behind.
3. The `prep serve` daemon is not stopped, so it keeps running a deleted binary.
4. Per-user state is left behind: `~/.local/state/prep/` (projects.json, serve.json, serve.lock, serve.log) and `~/.config/prep/`.
5. No single command or defined order; the binary location differs between `install.sh` (~/.local/bin) and `just install`.
6. Nothing documents uninstalling (README, knowledge).

Proposed direction (to settle with the user before definition): a `prep uninstall` command that stops the daemon, removes harness integrations without touching sibling plugins, optionally purges user state (`--purge`), and removes the binary; per-project `.prep/` data is never touched.

## Open questions
