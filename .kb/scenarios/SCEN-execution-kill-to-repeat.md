---
title: A kill can't find or store the owner's sales
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T01:31:38.224Z'
id: SCEN-execution-kill-to-repeat
type: scenario
---
Given a sale the owner confirmed for a halted fief, not at the broker yet, when a kill can't list it or can't store that it is to be cancelled, then the kill stands and says that it has to be repeated, and the repeated one cancels the sale.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.