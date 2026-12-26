---
title: The owner cancels an order they placed by hand
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:40:09.914Z'
id: SCEN-execution-hand-cancel
type: scenario
---
Given an order marked as placed with no transaction
When the owner cancels it
Then its reservation is released
And a transaction imported later fills nothing.