---
title: A transaction arrives for an intent nobody marked
status: active
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:44:21.523Z'
id: SCEN-execution-hand-held
type: scenario
---
Given an intent of a manual fief that waits for the owner
When the import brings a transaction that fits it
Then the owner is asked once whether it is that order
And nothing is booked and the fief stays active
When the owner says it is
Then the intent is marked on the transaction's day and filled by it.
Given an order marked as placed
When the import brings a transaction of more units, or in another currency
Then the owner is asked
When they say it is of the order
Then the one of more units is booked and the one in another currency is kept, and either suspends the fief.