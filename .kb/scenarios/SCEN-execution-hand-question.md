---
title: A fief is suspended while a transaction is held for its intent
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:55.776Z'
id: SCEN-execution-hand-question
type: scenario
---
Given a transaction held for an intent that waits for the owner
When its agent withdraws the intent
Then that is refused
When the fief is suspended and the owner says that the transaction is the order
Then the fill is booked to the fief, which stays suspended.