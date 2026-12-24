---
title: Integration tests of trades and orders made directly at the broker
status: active
sourceFile: cmd/core/gateway_direct_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:48.773Z'
id: TEST-core-gateway-direct-trades
type: test
---
On PostgreSQL and the simulated broker: units and cash nobody reported, direct trades that leave the fiefs whole or short, one that lags in the broker's figures, a direct order, fills that can't be booked, odd fees, an execution ID two bookings want, and a fill booked while the books are read.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.