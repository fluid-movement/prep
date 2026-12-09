---
title: Tests that kill the surviving mutants found in the serve design review
kind: code
tags:
  - tests
---

Several guarded behaviours have no test that fails when they break; the serve design review's mutation runs showed each of them surviving. Each one gets a test that fails under its mutation, so regressions in exit codes, tree depth, change coalescing, the post-update step and atomic writes are caught.

## Open questions
