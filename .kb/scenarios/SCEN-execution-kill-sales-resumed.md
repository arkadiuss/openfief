---
title: The core dies before a kill cancels the owner's sale
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T04:57:08.232Z'
id: SCEN-execution-kill-sales-resumed
type: scenario
---
Given a sale of the owner's that is open, when a kill is recorded and the core dies before it stores that the sale is to be cancelled, then another core cancels it, and leaves alone a sale the owner confirmed after the kill.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.