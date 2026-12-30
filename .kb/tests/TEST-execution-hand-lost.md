---
title: What an import has after it lost a part of an order
status: active
sourceFile: internal/execution/handlost_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts
  recorded_at: '2026-12-30T17:16:24.687Z'
id: TEST-execution-hand-lost
type: test
---
Tables of which transactions are asked about as a lost part or as one with more of the order, of what is missing once some of it has another name, and of what a transaction has besides the lost parts in it, none where that can't be told.