---
title: Given a fief holding units, when sales reserve them, then no two sales reserve the same units, a sale reserves only its fee beyond its exit-fee reserve, and an extra order whose fee does not fit is refused
status: active
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:32:06.708Z'
id: SCEN-fiefs-sale-reserves-units
type: scenario
---
Given a fief with a 5,000 PLN lease holding 10 units, when one sale reserves 6 units and another 5, then the second is refused with ErrUnitsNotAvailable; a sale of units the fief does not hold is refused the same way; a sale claims its units' share of the holding's exit-fee reserve and reserves only what its estimated fee, the larger of the agent's and the fee schedule's, is more than that share, with nothing offset by its proceeds; given a fief that used its whole lease, a sale that is not the holding's complete exit and whose fee does not fit what is available is refused with ErrNotAvailable, while the complete exit is reserved with its own fee capped at what is available.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table. It assumes the proposals in docs/proposals/control-plane.md as the design session ruled on them, which the author has not decided.