---
title: Routed orders wait while something is unavailable, and cancels go out
status: active
sourceFile: cmd/core/gateway_held_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:18:52.958Z'
id: TEST-core-gateway-held-orders
type: test
---
The audit log, the ledger or the reconciliation fails with orders routed and not sent, which wait, end or go out once it is back; a cancel is sent while the database is gone, busy or damaged.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.