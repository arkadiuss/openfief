---
title: Two of the instruments of a fief move further than the owner set
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304, D-260 and D-112, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T06:57:54.000Z'
id: SCEN-orchestration-price-move
type: scenario
---
Given an active fief whose owner set a price move of 5 percent.
When two instruments on its list close ten percent from their previous close on one day.
Then its agent is woken once and told of two price moves.