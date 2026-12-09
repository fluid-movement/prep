---
type: finding
title: Mutations checked (each reverted)
description: '- Skipping the Host check fails `TestHostAndSiteGuard`.'
date: "2026-12-09"
issue: 01M9DBY2STF90RCGH6CPS5D758
---

- Reversing the row order in the template data fails `TestIssueListMatchesView`.
- Ignoring `NoCreateLock` (creating the lock file) fails `TestNoCreateLockReadsWithoutCreatingTheLockFile` and `TestReadsCreateNoFilesAndLeaveTheRegistryAlone`.
- Dropping one palette token from the primitives fails `TestPrimitivesCarryEveryPaletteTokenForBothThemes`.

A first mutant that only added `O_CREATE` to the open in `lockExisting` survived. That is an equivalent mutant: the test removes `.prep/local`, so creating the file in a missing directory fails and means "no lock". Mutating the branch in `lock()` is the effective one.
