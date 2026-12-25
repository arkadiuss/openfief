---
title: Many orders are marked at once for few transactions
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:40:04.160Z'
id: SCEN-execution-hand-once
type: scenario
---
Given eight orders that all fit three transactions
When all are marked at once while the matching runs beside
Then three orders are filled, each by a transaction of its own
And five stay marked.