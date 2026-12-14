---
type: finding
title: userconfig.Save replaces a symlinked config.yaml with a regular file
description: Save writes a temp file and renames it over the path, so a symlink into a dotfiles repo becomes a plain file (target untouched).
date: "2026-12-14"
issue: 01M9TDYEKDZ2Y6DPKBJBPSMHF0
---

setup and setup --remove already did this; uninstall without --purge hits it when the harness list changes.
