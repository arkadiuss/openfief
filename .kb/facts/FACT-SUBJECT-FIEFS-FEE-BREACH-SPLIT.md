---
title: Fiefs Fee Breach Split
status: active
fact_kind: subject
subject_key: fiefs.fee_breach_split
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:34:51.801Z'
id: FACT-SUBJECT-FIEFS-FEE-BREACH-SPLIT
type: fact
---
The one rule under D-241 and D-247 by which a fill's fee, a buy's or a sale's, breaches when the fill takes more than its reservation held for it, judged on the fill's net effect: the part beyond the fee schedule's fee is past_fee_schedule, a reconciliation mismatch, and the part within it fee_past_reservation, which suspends nothing, up to the order's explained fees, and past_reservation, a lease breach, beyond them.