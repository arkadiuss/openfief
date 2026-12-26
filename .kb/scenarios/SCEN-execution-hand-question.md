---
title: A fief is suspended while a transaction is held for its intent
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:44:17.648Z'
id: SCEN-execution-hand-question
type: scenario
---
Given a transaction held for an intent that waits for the owner
When its agent withdraws the intent
Then that is refused
When the fief is suspended and the owner says that the transaction is the order
Then the fill is booked to the fief, which stays suspended.
And each part of the order that the owner was asked about before can still be booked.