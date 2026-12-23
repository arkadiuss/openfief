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
Walks a 5,000 PLN budget through reservations, sale reservations, partial and final fills, releases, the shortfall of fees and losses, gains swept to the sleeve, top-ups and lease changes, comparing each part of the usage, the exit-fee reserve and the available amount; follows the round trip P-13 reserves, a buy that leaves the lease fully used with its 10 PLN exit fee reserved and a sale whose first 1-unit fill carries the whole fee, paid by the exit-fee reserve with no breach, then a cancel that leaves a consistent state, a split order refused and the complete exit reserved; checks that a buy whose exit-fee reserve does not fit is refused, and that the reserve moves pro rata per holding, rounded once down to 8 places with an exact remainder; checks the breaches booked fills raise, past_fee_schedule for a fee past the schedule and past_reservation for one past only the agent's reservation among them, and a sale past the holdings; checks what a confirmed cancel's unfilled part releases for a buy and for a sale, and what of the exit-fee reserve goes back to the holding; checks a sale past the holdings' pro rata share and its exact unattributed remainder; a repeated fill; every refusal, fee schedules that fail or charge in another currency among them, that the budget is a value, and LotsCost and CheckLots against ledger lots.