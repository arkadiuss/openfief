---
title: Integration test of a core that dies after a kill is finished
status: active
sourceFile: cmd/core/gateway_finishedkill_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to merge the budget ledger's follow-ups into the order gateway, under decisions D-245, D-247, D-249 and D-275, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T02:39:04.407Z'
id: TEST-core-gateway-finished-kill
type: test
---
A kill, one that was cleared, a suspension and a revoke whose outcome is lost with the core: another core cancels the order all the same.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.