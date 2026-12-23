---
title: Given a cancelled sale whose fill paid a fee, when its unfilled units and then its reservation are released, then the usage never rises and no breach is raised
status: active
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:01.769Z'
id: SCEN-fiefs-release-never-breaches
type: scenario
---
Given a fief with a 5,000 PLN lease that used 4,950 PLN on 990 units at 5 PLN and reserved their sale at a 5 PLN limit with a 10 PLN fee, when the broker fills 1 unit at 5 PLN and charges the whole fee on it, then the paid fee counts in full as reserved and the usage is 4,955 PLN with no breach; when the cancel's unfilled 989 units are released and then the reservation, the usage stays 4,955 PLN, the paid fee moving to the shortfall, and the fief stays active. Given the same sale by a fief that used its whole lease, the partial fill that pays the fee breaches past_lease on the fill. A sale at a 1 PLN limit with a 15 PLN fee releases 4 unfilled units with the 4 PLN of allowance they were to pay for, its usage unchanged. Over 300 seeded random sequences, and over more than 10,000 enumerated sequences of sales and buys that end in a cancel, no release of any reservation or unfilled part raises the usage.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.