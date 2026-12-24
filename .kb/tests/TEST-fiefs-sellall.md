---
title: Table tests of SalePrice and Fief.SellAll
status: active
sourceFile: internal/fiefs/sellall_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:07.144Z'
id: TEST-fiefs-sellall
type: test
---
Prices sales at percentages in, at and past the range, from quotes with and without a tick, of zero, negative and from an earlier day; sells all of a suspended and a revoked fief at its full lease, twice; sells a holding with no quote only at the price the owner confirmed; and refuses a sell-all without an approval, an ID, a percentage in range or a price, or in another state. Checks which quotes price an order, by what the price is and its age in trading days.