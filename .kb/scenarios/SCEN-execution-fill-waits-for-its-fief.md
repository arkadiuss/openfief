---
title: A fill while the fief can't be read
status: active
origin:
  kind: agent
  ref: D-291 and D-247 in section 4 of docs/DESIGN.md, with the review of the owner's fee rule as the coordinator session relayed it, 2026-12-30
  recorded_at: '2026-12-30T16:48:05.345Z'
id: SCEN-execution-fill-waits-for-its-fief
type: scenario
---
Given an order placed for an active fief, when a fill of it is handed in while the fief's account can't be read, then it fails, no booking is stored and the fief stays active. When the same fill is handed in again and the account can be read, then it is booked and raises no breach. When the rows of the fief are gone, then the fill is kept as one that can't be booked.