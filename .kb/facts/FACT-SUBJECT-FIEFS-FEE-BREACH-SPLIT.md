---
title: Fiefs Fee Breach Split
status: active
fact_kind: subject
subject_key: fiefs.fee_breach_split
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:05:49.298Z'
id: FACT-SUBJECT-FIEFS-FEE-BREACH-SPLIT
type: fact
---
The one rule under proposals P-13 and P-24 by which a fill's fee, a buy's or a sale's, breaches when the fill takes more than its reservation held for it, judged on the fill's net effect: the part beyond the fee schedule's fee for the fill is past_fee_schedule, a reconciliation mismatch, and the part within it past_reservation, a lease breach and a bug signal.