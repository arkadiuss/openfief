---
title: Given a fief's sale, when a fill charges a fee, then the fee is paid from the exit-fee reserve and then the sale's own reservation, and a fee past both is past_fee_schedule or past_reservation
status: active
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:32:07.413Z'
id: SCEN-fiefs-sale-fee-nets-own-fill
type: scenario
---
Given a fief that sells 10 units it bought for 1,000 PLN, reserved at a 100 PLN limit with a 1 PLN fee and a fee schedule that charges nothing, when the broker fills all 10 at 1,000 PLN with a 2 PLN fee, or 1 unit at 100 PLN with a 102 PLN fee, then the fill is booked whole and raises past_fee_schedule; when the sale is reserved with a fee schedule of 0.1% with a 10 PLN minimum at a 100 PLN limit and filled at 1,500 PLN with the 15 PLN the schedule charges there, the fee past the reservation raises past_reservation; given the 998-unit round trip, a 1-unit fill that charges the whole 10 PLN fee is paid by the exit-fee reserve and raises no breach; given a fief that used its whole lease with no exit-fee reserve, a 10 PLN fee on a 1-unit fill raises past_fee_schedule and past_lease; a lease breach is judged on the fill's net effect only.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.