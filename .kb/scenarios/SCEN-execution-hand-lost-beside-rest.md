---
title: A booked part comes back under another name beside the rest
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's review of that day of the parts of an order placed by hand
  recorded_at: '2026-12-26T18:13:38.631Z'
id: SCEN-execution-hand-lost-beside-rest
type: scenario
---
Given an order of 10 units placed by hand, of which a part of 6 is booked
And an import that has lost that part, and has one transaction of 6 units and one of 4
When the owner says that the one of 6 is the lost part and the one of 4 is of the order
Then the fief has 10 units, in whichever order the answers come.
Given the owner says instead that a transaction isn't the lost part
Then they can still be asked whether it is a part of what is left.