---
title: A transaction asked about for one fief fits another's new order
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the orders placed by hand, 2026-12-26
  recorded_at: '2026-12-26T02:25:28.235Z'
id: SCEN-execution-hand-asked-before
type: scenario
---
Given a transaction held for an intent of one fief
When the owner marks a like order of another fief as placed
Then it isn't filled and both questions are open
When the owner says that the transaction isn't the first fief's
Then it fills the second's order.