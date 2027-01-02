---
title: A fief sells the lots of one day in the order of their fills, read back from PostgreSQL
status: active
sourceFile: cmd/core/budgetledger_recheck_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-249, and the review of alpha.4 on the order of a fief's lots
  recorded_at: '2027-01-01T16:50:43.000Z'
id: TEST-core-fief-lots-by-fill-time
type: test
---
Buys twice on one day under execution IDs whose text order is the reverse of the order of the fills, sells the units of one and checks that the lot of the later fill is left, with the times stored and with one of them missing.