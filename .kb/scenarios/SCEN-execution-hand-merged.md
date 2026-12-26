---
title: The parts of an order come back as one transaction
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's review of that day of the parts of an order placed by hand
  recorded_at: '2026-12-26T18:13:40.695Z'
id: SCEN-execution-hand-merged
type: scenario
---
Given an order of 10 units placed by hand, of which a part of 4 is booked
And an import that has one transaction of 10 units in its place
When the owner says that it is the whole order
Then 6 units are booked, for what the transaction costs and its fee beyond the part's
And the fief isn't suspended.