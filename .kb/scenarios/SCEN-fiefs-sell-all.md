---
title: Given a suspended or revoked fief, when the owner confirms a sell-all, then a complete exit of each holding's free units is reserved and its sale intents are made
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:15.087Z'
id: SCEN-fiefs-sell-all
type: scenario
---
Given a fief holding 1,000 units of TESTA, 10 of them reserved for a sale, and 10 of TESTB, its lease lowered to exactly its usage, when it is suspended by a kill or revoked and the owner's sell-all is 50% below quotes of 10 PLN and 18 PLN, then it reserves exits of 990 TESTA at 5 PLN and 10 TESTB at 9 PLN, its usage unchanged, and a second sell-all reserves nothing; one ISIN held under two symbols is two exits, each with a reservation of its own; a holding with no quote, or one six trading days old, of zero, in another currency or with a negative tick, is returned with its units and nothing reserved while the other is sold, and a second sell-all at the price the owner confirmed sells it; a sell-all without an approval, without an ID, of an active fief or of a revoked one handed over is refused; whatever the fief's mode, the sale intents are routed on an account with a trading connection and await the owner on one without, each allowed by the owner's sell-all naming its reservation, and what their orders left unsold is reported.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.