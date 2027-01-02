---
title: A review keeps the core's figures of its moment
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-320, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-01T23:20:28.000Z'
id: SCEN-orchestration-review-records
type: scenario
---
Given a fief whose agent is awake
When it writes its review
Then the core stores the fief's figures of that moment with it, each unknown one with why, and stores the review also when they can't be read.