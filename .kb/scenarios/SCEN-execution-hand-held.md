---
title: A transaction arrives for an intent nobody marked
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:46.345Z'
id: SCEN-execution-hand-held
type: scenario
---
Given an intent of a manual fief that waits for the owner
When the import brings a transaction that fits it
Then the owner is asked once whether it is that order
And nothing is booked and the fief stays active
When the owner says it is
Then the intent is marked on the transaction's day and filled by it.