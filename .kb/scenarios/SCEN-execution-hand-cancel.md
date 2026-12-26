---
title: The owner cancels an order they placed by hand
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:44:15.538Z'
id: SCEN-execution-hand-cancel
type: scenario
---
Given an order marked as placed with no transaction
When the owner cancels it
Then its reservation is released
And a transaction imported later fills nothing.
Given an order filled in part
When the owner cancels the rest
Then the part stays booked and nothing stays reserved.