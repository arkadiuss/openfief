---
title: Table tests of the budget's arithmetic for every case P-12 and P-13 spell out
status: active
sourceFile: internal/fiefs/lease_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:50.575Z'
id: TEST-fiefs-budget
type: test
---
Walks a 5,000 PLN budget through reservations, partial and final fills, releases, fees, losses, gains swept to the sleeve, top-ups and lease changes, comparing each part of the usage and the available amount; checks every refusal, other currencies, that the budget is a value, and LotsCost and CheckLots against ledger lots.