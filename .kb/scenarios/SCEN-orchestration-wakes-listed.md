---
title: A forgotten wake with a review stays listed
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-01T21:41:57.000Z'
id: SCEN-orchestration-wakes-listed
type: scenario
---
Given a fief with wakes, some with a review, written by two installs of its agent
When the wakes are forgotten
Then the list still has those with a review, newest first, each under its name, and none of another fief's.