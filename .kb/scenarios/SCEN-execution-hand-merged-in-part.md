---
title: A lost part comes back with some of the rest
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day on a lost part that comes back with some of the rest
  recorded_at: '2026-12-26T23:54:16.469Z'
id: SCEN-execution-hand-merged-in-part
type: scenario
---
Given an order of 10 units placed by hand, of which a part of 4 is booked
And an import that has one transaction of 6 units in its place
When the owner is asked whether it is that part and more of the order, and says yes
Then 2 units are booked and 4 are left
But after a no it may be another part of the order.