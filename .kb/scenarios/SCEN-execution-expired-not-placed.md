---
title: A routed intent waits past its expiry
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T04:57:12.758Z'
id: SCEN-execution-expired-not-placed
type: scenario
---
Given a routed intent that expires in a minute, when its order is about to be placed later than that, for the first time or after an attempt the broker never got, then no order is placed and its money is free.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.