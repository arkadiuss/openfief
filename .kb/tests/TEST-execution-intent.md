---
title: Table tests of the Intent and Order methods along D-249's two machines, the fills and the guards
status: active
sourceFile: internal/execution/intent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:36.295Z'
id: TEST-execution-intent
type: test
---
Applies each Intent method to an intent in every state of the intent's machine and each Order method to an order in every state of the order's machine, and checks the outcome and that the original is unchanged; checks Accept and CancelBeforeAccept from every intent state; walks partial, partial and final fills to reconciled; checks that fills past the limit or the order are booked with their breaches, marking the order for the reconciler, and that only unbookable fills, one without its execution ID among them, are refused; follows a cancel confirmation that overtakes an execution report, its unfilled and pending units, the commit that waits for them, a repeated fill and late fills within and beyond the confirmed quantity or a filled order; checks that a negative confirmation is refused and one below the reported fills marks the order, and that a cancel, kill or expiry confirming more units than the order had is accepted, marked for the reconciler, returns past_order and suspends a fief for a reconciliation mismatch through Raise; checks which orders are confirmed; checks the decision guards, the broker order guard, Submit's validation of a limit order, ToReserve for buys and ToReserveSale for sales.