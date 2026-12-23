---
title: Tests of the broker's corrections of an order's cancel and the owner's settling of it
status: active
sourceFile: internal/execution/correction_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:59.712Z'
id: TEST-execution-correction
type: test
---
Corrects a cancelled, committed, reconciled and settled order up and down and checks the record, what is released, what is awaited and the reconciler's mark; which of several confirmations is the newest, with and without a time from the broker, repeats and refusals; settles an order with and without the owner; drives a suspended fief whose reservation is stuck through both ways out to its reactivation, hand-over and close; and books a missing fill after settling.