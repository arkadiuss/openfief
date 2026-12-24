---
title: Integration tests of the order gateway with fills the ledger keeps or can't take
status: active
sourceFile: cmd/core/gateway_keptfills_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to merge the budget ledger's follow-ups into the order gateway, under decisions D-245, D-247, D-249 and D-275, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T02:39:03.383Z'
id: TEST-core-gateway-kept-fills
type: test
---
A kept fill whose order both sides agree on, before and after the order is over; the same fill reported again as it was; a fill under another order's execution ID; a fill that can be neither booked nor kept for now; a fief another change holds; a kill while changes that wait hold every connection of the core's pool.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.