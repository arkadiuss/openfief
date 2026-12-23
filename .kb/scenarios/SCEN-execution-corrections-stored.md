---
title: Given a cancel confirmed at 5 of 10 units, when it is corrected down, up and down again, then each unit is released once
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T21:20:28.319Z'
id: SCEN-execution-corrections-stored
type: scenario
---
Given an order of 10 units whose cancel is confirmed at 5, when later confirmations say 3, 5, 3, 2, 2 and 4, each delivered twice, then the fief holds what it would for the fewest of them, the order is marked for the reconciler from the first that went up, every one is a row and an older one is refused; given a correction, or the owner's settling, and the missing fill at the same moment, each reported twice, then the fill is booked once, at most one settling takes effect and nothing stays reserved; and settling without the owner's session is refused.

Amounts and instruments are synthetic.