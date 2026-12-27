---
title: An agent's order whose intent expires
status: active
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:36.896Z'
id: SCEN-execution-order-expires
type: scenario
---
Given an order of an agent that is on its way to the broker or working there
When the expiry of its intent passes
Then the order is cancelled at the broker, once
And what filled before stays the fief's, and the rest of its reservation is released once the cancel is confirmed.