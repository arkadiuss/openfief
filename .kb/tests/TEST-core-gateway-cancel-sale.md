---
title: The owner cancels a sale of their own
status: active
sourceFile: cmd/core/gateway_cancelsale_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T07:54:43.831Z'
id: TEST-core-gateway-cancel-sale
type: test
---
The owner cancels the sale a kill lists, under the kill, with no attempt at its order, one unanswered, open and filled in part, and one named by its reference alone; an agent's order is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.