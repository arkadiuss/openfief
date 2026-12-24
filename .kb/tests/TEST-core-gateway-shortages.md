---
title: The order gateway when an account is short of what its fiefs need
status: active
sourceFile: cmd/core/gateway_shortage_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:03.433Z'
id: TEST-core-gateway-shortages
type: test
---
Cash or units that leave the account while nobody can account for an order of another fief; a deposit nobody imported, before and after a direct trade that needs it; and one imported while a comparison reads the books.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.