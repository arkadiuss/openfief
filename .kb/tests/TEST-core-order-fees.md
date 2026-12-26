---
title: A fill is judged by its order's fees
status: active
sourceFile: cmd/core/orderfees_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:35:08.966Z'
id: TEST-core-order-fees
type: test
---
On PostgreSQL: the whole fee of a buy or a sale charged with its first fill leaves the fief active, and a second fee on top suspends it. Has the owner told once of a buy and of a sale whose parts are each charged the flat fee, with the fief active, and not again once they resolved it.