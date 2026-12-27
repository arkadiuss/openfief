---
title: An intent the owner places by hand ends as the next session opens
status: active
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:38.685Z'
id: SCEN-execution-manual-expires
type: scenario
---
Given an intent of a fief in manual mode whose session has closed
When the owner hasn't marked it placed and the next session opens
Then it ends and its reservation is released
And while the calendar can't be read, or says a later opening, it waits
But one the owner has marked placed doesn't end.