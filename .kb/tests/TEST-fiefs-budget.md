---
title: Table tests of the budget's arithmetic for every case P-12 and P-13 spell out
status: active
sourceFile: internal/fiefs/lease_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:38.739Z'
id: TEST-fiefs-budget
type: test
---
Walks a 5,000 PLN budget through reservations, sale reservations, partial and final fills, releases, the shortfall of fees and losses, gains swept to the sleeve, top-ups and lease changes, comparing each part of the usage and the available amount; checks the breaches booked fills raise, a sale past the holdings among them; reproduces the false past-lease breach a partial sale's fee above its own proceeds used to raise and shows it gone; checks what a confirmed cancel's unfilled part releases and a repeated fill; every refusal, other currencies, that the budget is a value, and LotsCost and CheckLots against ledger lots.