---
title: Given a cancelled sale whose fill paid a fee, when its unfilled units and then its reservation are released, then the usage and the exit-fee reserve never rise and no breach is raised
status: active
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:32:08.142Z'
id: SCEN-fiefs-release-never-breaches
type: scenario
---
Given the 996-unit round trip, when the broker fills 1 unit and charges the whole 10 PLN fee and the cancel's 995 unfilled units and then the reservation are released, the usage never rises, no breach is raised and the fief stays active; a sale's unfilled units go back while its fees stay reserved until its confirmed fills are booked, its unspent exit-fee reserve goes back to the holding whole when it leaves units unsold and is released when it sold all its units or the fief holds none, and a buy's unfilled units release their share of its exit-fee reserve. Given a fief that used its whole lease with no exit-fee reserve, the partial fill that pays the fee breaches on the fill, never on the release. Over 300 seeded random sequences, and over 40,000 enumerated sequences of sales and buys under two fee schedules that end in a cancel, no release of any reservation or unfilled part raises the usage or the exit-fee reserve.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.
