---
type: finding
title: Mutation check
description: Changing the intersection in view.Rows to a union made TestListViewAndFiltersIntersect and TestListTextDefaultIsTheFirstView fail.
date: "2026-12-09"
issue: 01M9DBZVQB1AZNEGMF895G9X6H
---

The mutation is reverted (the only diff in rows.go is the Match field).
