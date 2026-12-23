---
title: Execution Late Fills
status: active
fact_kind: subject
subject_key: execution.late_fills
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:47.022Z'
id: FACT-SUBJECT-EXECUTION-LATE-FILLS
type: fact
---
What happens under proposal P-25 to a fill the broker reports after an order's cancel confirmation or final fill: the confirmation's cumulative filled quantity, what is released and what stays reserved, and when a late fill is normal and when it breaches the order.