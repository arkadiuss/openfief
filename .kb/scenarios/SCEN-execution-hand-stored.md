---
title: The core stops between a match and its fill
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:45.601Z'
id: SCEN-execution-hand-stored
type: scenario
---
Given a transaction matched to an order whose fill could not be booked
When the import loses the transaction and the matching runs again
Then the fill is booked at the total the import had said
And nothing stays reserved.