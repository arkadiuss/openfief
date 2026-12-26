---
title: A holding sold the day it was bought gets its final close
status: active
origin:
  kind: agent
  ref: Coordinator session's findings in the fief's value, 2026-12-25
  recorded_at: '2026-12-25T18:58:58.948Z'
id: SCEN-ingest-ended-holdings-priced
type: scenario
---
Given an instrument bought and sold on the same day,

When the syncs of the next days run,

Then each asks for it until a close from after that day is stored, and none does from the 11th day after its last held day on.