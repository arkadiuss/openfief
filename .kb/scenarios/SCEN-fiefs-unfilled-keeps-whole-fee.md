---
title: Given a cancel that confirms fills not yet reported, when its unfilled part is released, then the order's whole reserved fee stays until those fills are booked
status: active
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:11.443Z'
id: SCEN-fiefs-unfilled-keeps-whole-fee
type: scenario
---
Given a fief that bought 20 units at a 100 PLN limit under a fee schedule of 0.1% with a 10 PLN minimum, its holding's exit-fee reserve the 10 PLN minimum, and reserved their sale at a 100 PLN limit with 30 PLN of fees, when 10 units fill with a 10 PLN fee and the cancel confirms 12 units filled, then releasing the 8 unfilled units releases no fee and gives nothing back to the holding, and the 2 units still to be reported, filled one at a time with the whole 10 PLN minimum each, raise no breach, though the schedule charges 10 PLN for 2 units at the limit; given a sale whose agent estimated 15 PLN of fees above the schedule's 10 PLN, releasing 4 unfilled units keeps the 15 PLN until the reservation is released, which gives it back; given a sale cancelled before any fill, releasing its unfilled units gives nothing back and releasing the reservation returns its whole 10 PLN exit-fee reserve to the holding.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.