---
title: The import goes past the days of an order
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:52.183Z'
id: SCEN-execution-hand-missing
type: scenario
---
Given an order marked as placed with no transaction
When two months pass
Then nothing is told or released
When the import has a balance dated five days after the placing
Then the owner is told once that the order has no transaction
And its reservation stays.