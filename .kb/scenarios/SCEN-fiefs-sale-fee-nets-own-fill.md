---
title: Given a fief that used its whole lease, when a partial sale's fill charges a fee above its own proceeds, then the reserved fee covers it and no lease breach is raised
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:48.188Z'
id: SCEN-fiefs-sale-fee-nets-own-fill
type: scenario
---
Given a fief with a 5,000 PLN lease that used all of it on 1,000 units at 5 PLN and reserved their sale at a 5 PLN limit with a 10 PLN fee, when the broker fills 1 unit at 5 PLN and charges the whole 10 PLN fee on it, then the fill is booked with no breach and the usage is 4,995 PLN, where booking its fee and its proceeds as two steps put it at 5,005 PLN with a past_lease breach; when the other 999 units fill at 5.02 PLN, their gain wins the fee back and 9.98 PLN is swept, as one fill of the whole sale would; a fee above the reserved fee and the fill's own proceeds raises past_reservation, and a cancel that leaves the paid fee to units no longer sold reports past_lease when it is released.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.