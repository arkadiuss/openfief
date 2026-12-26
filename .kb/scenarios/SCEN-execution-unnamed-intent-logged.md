---
title: The market data calls a listed instrument by another name
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to merge the order gateway's audit with the fiefs' rules, 2026-12-25
  recorded_at: '2026-12-25T19:49:08.196Z'
id: SCEN-execution-unnamed-intent-logged
type: scenario
---
Given a fief whose allow-list has an instrument
And market data that has another symbol for its ISIN
When the fief's agent sends an intent for it
Then the core's log warns with the fief's ID
And the line has neither the ISIN nor a symbol