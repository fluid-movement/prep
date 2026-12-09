---
title: 'prep serve: knowledge screens and markdown rendering'
kind: code
parent: 01M9DBTND53BS34QRNR3EE5PM5
depends_on:
  - 01M9DBY2STF90RCGH6CPS5D758
tags:
  - serve
---

The web UI shows each project's knowledge base: the list of decisions and findings in the TUI's order and each entry, with links back to the issues that cite it and to superseding entries. Issue detail links to its knowledge entries. Markdown in issues and entries renders properly, including tables and task lists; text in angle brackets such as <id> stays visible; links between knowledge entries and issues lead to the right pages; external links open outside; nothing in a record can run script.

## Open questions
