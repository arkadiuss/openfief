---
title: Given a fief with room for a sale's fee, when a partial sale's fill charges a fee above its own proceeds, then the reserved fee covers it and the fill is judged on its net effect
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:05.082Z'
id: SCEN-fiefs-sale-fee-nets-own-fill
type: scenario
---
Given a fief with a 5,000 PLN lease that used 4,950 PLN on 990 units at 5 PLN and reserved their sale at a 5 PLN limit with a 10 PLN fee, when the broker fills 1 unit at 5 PLN and charges the whole 10 PLN fee on it, then the fill is booked with no breach, the paid fee is reserved usage in full and the usage is 4,955 PLN; when the other 989 units fill at about 5.02 PLN, their gain wins the fee back and 9.98 PLN is swept, as one fill of the whole sale would; a fee above the reserved fee and the fill's own proceeds raises past_reservation; and a fief that used its whole lease breaches past_lease on the partial fill that pays the fee, not on a later release.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.