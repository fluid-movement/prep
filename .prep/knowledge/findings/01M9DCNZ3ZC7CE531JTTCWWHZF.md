---
type: finding
title: Mutant results for each new test
description: 'Each test was checked against its mutant, and the source was restored afterwards (cmp against backups confirmed it): - E_CONFLICT -> exitFail (cli.go, conflict case): TestConflictExitsWithCode3 fails with "exit = 1, want 3".'
date: "2026-12-09"
issue: 01M9DBZSPDM5T4KFVK9MJ8Z49A
---

- `s.Depth++` removed (read.go): TestTreeListNestsChildrenByDepth fails with "depth = 0, want 1".
- `a.json = on` replaced by `a.json = true` (cli.go): TestJSONFlagFalseIsNotJSON fails, printing JSON for `--json=false`.
- refresh exec replaced by `exec.Command("true")` (update.go): TestUpdateRunsTheNewBinaryToRefresh fails, the new binary never runs.
- watch merge keeps only the new flags (watch.go, `_ = old`): TestQueuedTreeReportSurvivesLocalCoalescing fails with "merged report lost a flag: {Tree:false Local:true}".
- writeFile writes the record in place before the temp-and-rename (write.go): TestWriteFileReplacesByRename fails because the held old file shows the new content. This is a stand-in for the plain os.WriteFile mutant from the review, not that exact mutant.
