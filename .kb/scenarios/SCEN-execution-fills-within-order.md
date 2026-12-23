---
title: Given a working limit order for 10 units, when fills arrive, then every fill is booked and one past its limit or its order raises a breach
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:04.436Z'
id: SCEN-execution-fills-within-order
type: scenario
---
Given a working buy of 10 units at a 100 PLN limit, when fills of 3, 3 and 4 units arrive at or below the limit, then the first two are partial fills and the third is the final fill, with no breach; a buy's fill above its limit or a sale's below it is booked with a past-limit breach, and a fill of 11 units is booked as the final fill with a past-order breach, both of which suspend an active fief for a reconciliation mismatch; when a fief books a fill whose cost and fee pass its reservation, it is booked with a past-reservation breach and the active fief is suspended for a lease breach; only a fill of no units, at no price, with a negative fee or in another currency is refused, with ErrInvalidFill.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.