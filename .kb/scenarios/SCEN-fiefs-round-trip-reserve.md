---
title: Given a 5,000 PLN lease and a fee schedule with a 10 PLN minimum, when a fief buys up to its whole lease and sells, then the exit fee is reserved and paid with no breach
status: active
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:32:05.874Z'
id: SCEN-fiefs-round-trip-reserve
type: scenario
---
Given a fief with a 5,000 PLN lease and a fee schedule of 0.1% with a 10 PLN minimum, when it reserves a buy of 1,000 units at a 5 PLN limit, the buy is refused, as its exit-fee reserve does not fit; a buy of 998 units at 5 PLN reserves 4,990 PLN and the 10 PLN exit fee, the usage exactly 5,000 PLN, and its fill moves the 10 PLN to the holding; a sale of all 998 at a 5 PLN limit claims the 10 PLN and reserves nothing more; when the broker fills 1 unit at 5 PLN and charges the whole 10 PLN fee on it, the exit-fee reserve pays it and no breach is raised; when the rest is cancelled and released, the fief holds 997 units with no reservation, no exit-fee reserve and a consistent usage, a split sale of 500 whose fee does not fit is refused with ErrNotAvailable, and the complete exit of the 997 is reserved. A buy of 3 units filled one then two moves 3.33333334 PLN and then the rest of 10 PLN to the holding; sales of 1 and 2 units claim 3.33333333 PLN and 6.66666667 PLN, rounded down to 8 places with the remainder exact; the unspent reserve of an unsold sale goes back to the holding, and a holding sold to none keeps none. Over 300 seeded random sequences and over 40,000 enumerated sequences, the exit-fee reserve is never negative and no release raises it.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.