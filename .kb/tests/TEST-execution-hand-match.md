---
title: What transaction fits what order placed by hand
status: active
sourceFile: internal/execution/handmatch_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:44:11.373Z'
id: TEST-execution-hand-match
type: test
---
Table tests of the days, the instrument, the side and the quantity, of several that fit, and of a transaction of the ledger as a fill. Every other way in which a transaction may be of an order: a part of one that waits, a part past the limit or on another day, more units, and another currency.