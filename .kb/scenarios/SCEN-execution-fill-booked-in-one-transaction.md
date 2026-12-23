---
title: Given a working order, when its fill and its cancel are reported several times at once, then the fill is booked once and the rest is released
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:50.748Z'
id: SCEN-execution-fill-booked-in-one-transaction
type: scenario
---
Given a working order of 10 units, when a fill of 4 is reported five times and a cancel confirming 4 filled twice, all at once, then the fill is booked once, the fief stays active, and once settled only the cost of 4 units, their share of the exit-fee reserve and the fill's fee as a shortfall are left; an execution ID of another order, of the same fief or another, changes nothing.

Amounts and instruments are synthetic.