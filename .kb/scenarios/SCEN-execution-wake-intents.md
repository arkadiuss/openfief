---
title: A wake's intents are counted by what became of them
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-02T00:39:55.000Z'
id: SCEN-execution-wake-intents
type: scenario
---
Given intents sent in two wakes, one denied by a rule, one filled in part and cancelled
When the owner's read asks for them
Then each wake's are counted by outcome, and the span of time names the deny, the fill and the ended orders.