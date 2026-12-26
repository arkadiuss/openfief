---
title: The import brings the fill of an order placed by hand
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:40.009Z'
id: SCEN-execution-hand-match
type: scenario
---
Given an intent of a manual fief that waits for the owner
When the owner places its order at the institution and marks it as placed
And the account's import brings a transaction for the same units two days later
Then the transaction is the order's fill, at the import's price and fee
And nothing stays reserved.