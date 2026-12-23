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
Walks a 5,000 PLN budget through reservations, sale reservations, partial and final fills, releases, the shortfall of fees and losses, gains swept to the sleeve, top-ups and lease changes, comparing each part of the usage and the available amount; checks the breaches booked fills raise, a sale past the holdings among them, and a partial sale whose paid fee takes a whole lease past it on the fill; follows a partial sale whose fee is above its own proceeds within a lease with room for it, the paid fee counting as reserved and won back by the rest's gain; checks what a confirmed cancel's unfilled part releases, for a buy, for a sale whose paid fee moves to the shortfall with the usage unchanged, and for a sale whose unpaid fee allowance goes back with its unfilled units; checks a sale past the holdings' pro rata share, rounded once down to 8 places, and its exact unattributed remainder; a repeated fill; every refusal, other currencies, that the budget is a value, and LotsCost and CheckLots against ledger lots.