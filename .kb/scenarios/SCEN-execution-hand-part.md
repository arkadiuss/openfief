---
title: An order arrives in parts
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:36.620Z'
id: SCEN-execution-hand-part
type: scenario
---
Given an order of ten units marked as placed
When the import brings a purchase of four and goes past the fifth day
Then nothing is filled
And the owner is told that the order has no transaction and that the purchase may be a part of it.