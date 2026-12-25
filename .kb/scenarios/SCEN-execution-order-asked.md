---
title: An order waits for the owner
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:21.120Z'
id: SCEN-execution-order-asked
type: scenario
---
Given an intent of a fief in approve-each mode, when the core asks for what waits, then one request holds the whole order until the session closes or the intent expires; and when the owner denies it or doesn't answer in time, then the intent is released.