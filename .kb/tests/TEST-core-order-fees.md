---
title: A fill is judged by its order's fees
status: active
sourceFile: cmd/core/orderfees_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the second review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T18:53:19.414Z'
id: TEST-core-order-fees
type: test
---
On PostgreSQL: the whole fee of a buy or a sale charged with its first fill leaves the fief active, and a second fee on top suspends it.