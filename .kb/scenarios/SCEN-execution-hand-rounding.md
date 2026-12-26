---
title: A purchase at a limit with a part of a grosz
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:13:11.900Z'
id: SCEN-execution-hand-rounding
type: scenario
---
Given an order of three units at a limit of 100.332 PLN
When the import brings its purchase for 301 PLN
Then it is the order's fill and the fief's cost is 301 PLN
And the fief isn't suspended.