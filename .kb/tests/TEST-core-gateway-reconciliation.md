---
title: Integration tests of the reconciliation on PostgreSQL and the simulated broker
status: active
sourceFile: cmd/core/gateway_reconcile_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:50.503Z'
id: TEST-core-gateway-reconciliation
type: test
---
Missing units and cash, late fills and figures, an over-reported cancel, stray and double orders, a stale or failed reconciliation, a fief that can't be read, replicas comparing at once and a suspension that fails.