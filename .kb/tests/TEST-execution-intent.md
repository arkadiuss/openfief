---
title: Table tests of the Intent methods along P-25's edges, its fills and its guards
status: active
sourceFile: internal/execution/intent_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:58.582Z'
id: TEST-execution-intent
type: test
---
Applies each Intent method to an intent in every state of P-25 and checks the outcome and that the original is unchanged; walks partial, partial and final fills to reconciled; checks the refused fills, the decision guards, the broker order guard, Submit's validation of a limit order, and ToReserve for buys and sales.