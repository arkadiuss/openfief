---
title: The owner said the wrong day
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:13:03.488Z'
id: SCEN-execution-hand-day
type: scenario
---
Given an order marked as placed on the thirteenth and a transaction of the twelfth
When the owner corrects the day to the twelfth
Then the transaction is the order's fill
And the day can't be corrected any more.