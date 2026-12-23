---
title: Execution Fill Without Order
status: active
fact_kind: subject
subject_key: execution.fill_without_order
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:02:11.000Z'
id: FACT-SUBJECT-EXECUTION-FILL-WITHOUT-ORDER
type: fact
---
What a broker's fill of an intent that has no order yet does, by where the intent is (D-247, D-249). Not a fill of an order, whichever state it is in, which execution.late_fills covers.