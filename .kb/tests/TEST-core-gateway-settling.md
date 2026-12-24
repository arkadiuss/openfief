---
title: Integration tests of orders nobody can account for
status: active
sourceFile: cmd/core/gateway_settling_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:22.134Z'
id: TEST-core-gateway-settling
type: test
---
On PostgreSQL and the simulated broker: such an order suspends its fief at once, a buy and a sale are settled together or not at all, orders of two accounts are refused, an account that differs refuses, and the next approval names what was settled.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.