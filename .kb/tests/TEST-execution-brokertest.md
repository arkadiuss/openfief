---
title: 'Table tests of the simulated broker: rejections, partial and final fills, cancel, manual trades and an intent driven to reconciled'
status: active
sourceFile: internal/execution/brokertest/brokertest_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:13:04.332Z'
id: TEST-execution-brokertest
type: test
---
Builds a broker with synthetic cash and made-up instruments and checks every rejection reason, a buy filled in two parts at scripted prices with its fee and times, a sale's proceeds, cancellation releasing held cash, overfill, manual trades with no order, and an intent driven through it from routed to reconciled. No network and no wall clock.