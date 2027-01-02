---
title: The owner reads what the agent did in each wake
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-297 and D-298 and D-320, with the coordinator session's brief on reading the agent's reviews, 2027-01-02
  recorded_at: '2027-01-02T02:30:27.000Z'
id: SCEN-views-fief-wake-reads
type: scenario
---
Given a fief whose agent was woken and wrote a review
When the owner or a reader asks for its wakes
Then each wake is listed with what became of its intents, and its review is given only with the thesis grant, its instruments named from the core's records.