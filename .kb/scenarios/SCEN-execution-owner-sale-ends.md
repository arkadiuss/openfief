---
title: The owner's sale ends with its session
status: active
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:40.741Z'
id: SCEN-execution-owner-sale-ends
type: scenario
---
Given a sale the owner made of what a fief holds
When its session closes and units are unsold
Then its order is cancelled, also while nobody knows whether the broker has it
And an attention item tells the owner that units are left
But not where all were sold, or where the owner cancelled the sale.