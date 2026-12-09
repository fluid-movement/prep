---
schema: 1
id: 01M4N72MS7N69A2QJ356M0P8H2
name: prep
---

# prep

Workflow engine and memory for coding agents. Built with prep itself since the first implementation slice.

## Definition of Done

- go test ./... passes
- prep check reports no errors
- prep fmt --check passes
- knowledge entries describing changed behavior are updated
- Tests never read or write the real HOME, XDG state or XDG config directories; packages that touch them guard this in TestMain
