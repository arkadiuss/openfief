---
title: 'Table tests of the simulated broker: rejections, partial and final fills, cancel, manual trades and a buy driven through it and a fief''s budget'
status: active
sourceFile: internal/execution/brokertest/brokertest_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:34.954Z'
id: TEST-execution-brokertest
type: test
---
Builds a broker with synthetic cash and made-up instruments and checks every rejection reason, a buy filled in two parts at scripted prices with its fee and times, a sale's proceeds, cancellation releasing held cash, overfill, manual trades with no order, and a buy driven through it and an active fief's budget from its reservation to its reconciled order, every fill booked to the fief and the rest of the reservation released. No network and no wall clock.