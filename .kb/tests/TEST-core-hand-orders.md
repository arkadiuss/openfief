---
title: Orders placed by hand, over the ledger and the import
status: active
sourceFile: cmd/core/handorders_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:22.470Z'
id: TEST-core-hand-orders
type: test
---
Marks orders of a manual fief as placed and matches them to the transactions of an account's real import on PostgreSQL: once, late, twice at once, after a crash and after the import changed.