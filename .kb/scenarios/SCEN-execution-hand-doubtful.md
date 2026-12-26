---
title: One purchase fits the orders of two fiefs
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:26.398Z'
id: SCEN-execution-hand-doubtful
type: scenario
---
Given orders of two fiefs for the same units, marked as placed
When the import brings one purchase within both limits
Then neither is filled and the owner is asked
When they name the second fief's order
Then that one is filled and the first stays marked.