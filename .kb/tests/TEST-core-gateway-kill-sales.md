---
title: The owner's sales around a kill
status: active
sourceFile: cmd/core/gateway_killsales_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Coordinator session''s brief for the order gateway: a kill spares the owner''s open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24'
  recorded_at: '2026-12-24T06:47:12.033Z'
id: TEST-core-gateway-kill-sales
type: test
---
Kills with a sale of the owner's confirmed before, during and after them, with failures of the kill, a core that dies, a repeat and a clear, against PostgreSQL and the simulated broker.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.