---
title: Given an intent that needs no approval, when it is reserved, then it is routed at once or by a later round
status: active
origin:
  kind: agent
  ref: Author decisions D-235, D-248, D-249 and D-276 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T07:01:57.000Z'
id: SCEN-execution-routed-once-reserved
type: scenario
---
Given autotrade mode, when an agent submits an intent the rules allow, then it is routed before the agent is answered. Given market data that goes away in between, then the agent is told that the intent is reserved, and a round routes it once the data is back and its pause is over. Given an intent past its expiry, then a round releases it with its reservation, also one that awaits the owner.