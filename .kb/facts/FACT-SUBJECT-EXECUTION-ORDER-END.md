---
title: The end of an order at the broker
status: active
fact_kind: subject
subject_key: execution.order_end
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:22.263Z'
id: FACT-SUBJECT-EXECUTION-ORDER-END
type: fact
---
An order that is routed or working ends with its intent's expiry, or the owner's own sale with the close of the session it was made for: it is cancelled.