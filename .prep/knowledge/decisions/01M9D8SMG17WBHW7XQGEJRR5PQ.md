---
type: decision
title: 'prep serve: one detached daemon for all projects, started explicitly, read-only v1'
description: 'User, 2026-12-09. prep serve starts one daemon per machine that serves every registered project; it detaches, so no process stays in the terminal. It starts only when the user runs prep serve (for example from their startup scripts), never automatically from hooks or other commands: not everyone needs it, and an automatic start could cause problems in places such as Claude cloud environments. prep serve stop stops it, prep serve status reports on it, and prep serve open opens the page in the default browser; more subcommands may follow. terminal-browser automation stays out of this repository and belongs in the user''s local setup. The server listens only on this machine; projects come from the existing project registry. Version 1 is read-only because the user hardly ever edits issues by hand: all interaction runs through the agent. The one action in v1 is copying an issue ID to the clipboard for use in an agent session, a common interaction. v1 screens: an overview of all projects, the issue list with tree and saved views, issue detail, and knowledge browsing with links; the Agent screen and Usage come later. Changes under .prep/ appear without a full page reload.'
date: "2026-12-09"
scope:
  - '**'
supersedes:
  - 01M9D8BGH6VPSY5ZMZ5XQV98RV
---


