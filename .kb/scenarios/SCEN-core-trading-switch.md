---
title: Given a core started without the trading flag, when it starts, then it makes no order gateway
status: active
origin:
  kind: agent
  ref: Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:07:28.000Z'
id: SCEN-core-trading-switch
type: scenario
---
Given a core started without the trading flag, then it makes no budget ledger, no order gateway and no connection for them. Given one started with simulated, then it makes them once, and an intent goes to the simulated broker. Given any other value, then it refuses to start.