---
title: Integration tests of the order gateway on PostgreSQL and the simulated broker
status: active
sourceFile: cmd/core/gateway_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:11.654Z'
id: TEST-core-order-gateway
type: test
---
Places, fills and reconciles an order; loses answers and requests; crashes on each side of the call; races replicas; halts a fief before, during and after the call; cancels while the ledger, the outbox, the rules, a fief's rows or the database fail; books repeated and reversed events once.