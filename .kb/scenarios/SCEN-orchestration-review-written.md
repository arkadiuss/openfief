---
title: The agent writes its review and starts the next wake from it
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T21:23:18.000Z'
id: SCEN-orchestration-review-written
type: scenario
---
Given a fief's agent in its wake
When it writes a review and is woken again
Then the wake hands it that review, with the thesis version the core recorded.