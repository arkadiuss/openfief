---
title: Execution Fills
status: active
fact_kind: subject
subject_key: execution.fills
origin:
  kind: agent
  ref: Proposals P-12, P-13 and P-25 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions, 2026-12-23
  recorded_at: '2026-12-23T01:35:47.501Z'
id: FACT-SUBJECT-EXECUTION-FILLS
type: fact
---
The fills a broker reports against an intent's order: their quantity, price, fee and time, which are partial or final fills of its limit order, and the lease breach a fill past its limit, its order's remaining units or its reservation raises when it is booked.