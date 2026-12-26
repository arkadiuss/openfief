---
title: Fiefs Sale Fill Fee
status: active
fact_kind: subject
subject_key: fiefs.sale_fill_fee
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:34:53.553Z'
id: FACT-SUBJECT-FIEFS-SALE-FILL-FEE
type: fact
---
How one fill of a fief's sale books its fee under D-241 and D-247: the fill is one record booked whole, its fee is paid from the sale's exit-fee reserve first and then from its own reservation, and a fee past both is split between past_fee_schedule, the broker charging past the fee schedule, and fee_past_reservation, fees the schedule explains that one reservation doesn't hold.