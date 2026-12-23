---
title: Integration tests of the reconciliation on PostgreSQL and the simulated broker
status: active
sourceFile: cmd/core/gateway_reconcile_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:12.393Z'
id: TEST-core-gateway-reconciliation
type: test
---
The owner's own trades, missing units and cash, late fills and figures, an over-reported cancel, stray and double orders, a stale or failed reconciliation, a fief that can't be read, replicas comparing at once and a suspension that fails.