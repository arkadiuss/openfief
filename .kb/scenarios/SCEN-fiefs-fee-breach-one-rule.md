---
title: Given a fill, when its fee is judged, then the part past the fee schedule is past_fee_schedule whatever was reserved, and what else is past its reservation is past_reservation, for a buy and a sale alike
status: active
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:10.702Z'
id: SCEN-fiefs-fee-breach-one-rule
type: scenario
---
Given a fief with a 5,000 PLN lease, when a buy of 1 unit reserved at a 100 PLN limit with no fee allowance is filled at 100 PLN with a 2 PLN fee under a fee schedule that charges nothing, then the fill is booked and raises past_fee_schedule; when a buy reserved at a 100 PLN limit with the agent's 5 PLN fee under a fee schedule that charged nothing is filled at 100 PLN with a 12 PLN fee once the schedule is 0.1% with a 10 PLN minimum, it raises past_fee_schedule for the 2 PLN past the schedule's fee and past_reservation, a bug signal, for the 5 PLN within it but past the reservation; when the same buy is reserved under the 0.1% schedule with its 10 PLN minimum, it reserves the schedule's 10 PLN fee whatever the agent expects, and the 12 PLN fee raises past_fee_schedule alone; when a buy reserved at a 100 PLN limit is filled at 90 PLN with a 10 PLN fee, as the 0.1% schedule charges, its cost and fee together fit and it raises nothing; when a buy or a sale reserved with the agent's 500 PLN fee under that schedule is charged those 500 PLN, it raises past_fee_schedule though the reservation covers it; when a sale of 10 units reserved with the schedule's 10 PLN fee is filled at its limit in two fills of 5 units, each charging the 10 PLN minimum, the second raises past_reservation; a buy's fee of 1 PLN past a reservation the lease cannot hold raises past_reservation and past_lease; under a fee schedule that fails, a buy's or a sale's fill within its reservation raises nothing, a fee past it raises fee_not_checked, and a buy whose cost is past it too raises past_reservation besides, each booked with the broker's fee.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.