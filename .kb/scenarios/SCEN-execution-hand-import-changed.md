---
title: The import loses a matched transaction
status: active
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:58.005Z'
id: SCEN-execution-hand-import-changed
type: scenario
---
Given an order placed by hand that a transaction filled
When the import loses the transaction
Then the fill stays and the owner is told once
And no other order is matched to the transaction when it comes back.