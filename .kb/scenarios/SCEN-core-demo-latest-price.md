---
title: Given stored closes, when the latest price is asked for, then it is the last one that isn't after today
status: active
origin:
  kind: agent
  ref: Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T06:48:52.000Z'
id: SCEN-core-demo-latest-price
type: scenario
---
Given closes of yesterday and tomorrow, then yesterday's is the latest price. Given none in the last 28 days, then there is none.