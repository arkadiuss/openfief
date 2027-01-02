---
title: The owner sets what wakes a fief and reads it back
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304 and D-260, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T07:58:08.000Z'
id: SCEN-orchestration-wake-settings
type: scenario
---
Given a fief whose owner set nothing.
When the owner sets a weekly schedule, a cap of one and a price move of 4 percent together.
Then the three are read back, each has its audit entry, and a change with one value refused stores none of it.