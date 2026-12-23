---
title: Fiefs Sale Fill Fee
status: active
fact_kind: subject
subject_key: fiefs.sale_fill_fee
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:43.375Z'
id: FACT-SUBJECT-FIEFS-SALE-FILL-FEE
type: fact
---
How one fill of a fief's sale books its fee under proposals P-12, P-13 and P-25: the fee nets against that fill's own proceeds, the sale's reserved fee covers it, any excess over the reserved fee nets against the same fill's proceeds, and a lease breach is judged on the fill's net effect, never on a step in between.