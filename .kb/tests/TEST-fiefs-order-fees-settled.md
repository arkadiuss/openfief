---
title: The fees of an order's parts, and of what a settled order filled, are judged
status: active
sourceFile: internal/fiefs/orderfee_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:35:07.516Z'
id: TEST-fiefs-order-fees-settled
type: test
---
Tables: a fee of the whole order whose rest was cancelled, one charged while no schedule could be read, a schedule that still can't be read, and one told of already; and a part of a holding sold on a fully used lease. Books orders in five parts, a buy's and a sale's, each charged a minimum or its fee rounded up, on a lease with room and on one used whole, and checks that each is booked, the fief stays active, settling raises nothing, and a buy's fees that take a used lease past it leave nothing available and each holding's one exit possible; and checks the bound of what suspends nothing, a grosz on each side.