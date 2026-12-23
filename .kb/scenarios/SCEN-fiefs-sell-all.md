---
title: Given a suspended or revoked fief, when the owner confirms a sell-all, then a complete exit of each holding's free units is reserved and its sale intents are made
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:08.895Z'
id: SCEN-fiefs-sell-all
type: scenario
---
Given a fief holding 1,000 units of TESTA, 10 of them reserved for a sale, and 10 of TESTB, its lease lowered to exactly its usage, when it is suspended by a kill or revoked and the owner's sell-all gives limits of 5 PLN and 9 PLN, then it reserves exits of 990 TESTA and 10 TESTB, its usage unchanged, and a second sell-all reserves nothing; a sell-all without an approval, without an ID, without a limit for a holding, of an active fief or of a revoked one handed over is refused; the sale intents await the owner in manual mode and are routed in any other, each allowed by the owner's sell-all naming its reservation.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.