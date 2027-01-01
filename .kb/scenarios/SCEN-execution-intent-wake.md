---
title: An order leads to the review of the wake that sent it
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T20:48:20.000Z'
id: SCEN-execution-intent-wake
type: scenario
---
Given a fief's agent in its wake
When it sends an intent and writes its review
Then the intent names that wake, also after the same intent is sent again in a later one.