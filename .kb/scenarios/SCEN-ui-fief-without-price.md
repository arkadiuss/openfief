---
title: The page of a fief says why an instrument has no price
status: active
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:34:19.499Z'
id: SCEN-ui-fief-without-price
type: scenario
---
Given a fief that may trade an instrument without a close of the last 30 days, and a market-data connector that may not be told what fiefs may trade,

When the owner opens the fief,

Then the instrument is marked and the page says that the connector isn't asked for it and what the owner can do.