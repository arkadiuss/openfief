---
title: The owner's sales a kill left to do
status: active
sourceFile: cmd/core/gateway_killsales_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T04:57:05.482Z'
id: TEST-core-gateway-kill-sales
type: test
---
Crashes after a kill is recorded, with a sale of the owner's open, against PostgreSQL and the simulated broker.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.