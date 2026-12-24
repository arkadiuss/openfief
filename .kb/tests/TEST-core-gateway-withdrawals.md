---
title: An agent withdraws its intent
status: active
sourceFile: cmd/core/gateway_withdraw_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, by which a kill spares the owner's open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24
  recorded_at: '2026-12-24T07:13:16.514Z'
id: TEST-core-gateway-withdrawals
type: test
---
Withdrawals of an intent that is reserved, waits, is routed, has an unanswered call, works, or is filled in part or in full, also at the same time as its approval and its placing, against PostgreSQL and the simulated broker.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.