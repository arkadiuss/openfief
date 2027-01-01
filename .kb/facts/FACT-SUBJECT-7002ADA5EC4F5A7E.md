---
title: Treasurybonds Payout
status: active
text_ref: design-decisions:D-135#1
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:design-decisions-d-135-1
  - lane:strict
  - fact:subject
  - vocabulary:new-subject
fact_kind: subject
subject_key: treasurybonds.payout
canonical_key: treasurybonds.payout
claim_key: CLAIM-D1992B86C4A73BC8
claim_text: 'Each hand-entered bond account must have a payout setting matching the option the bond registry offers: coupons and maturities stay as the account''s cash, or are paid out.'
origin:
  kind: agent
  recorded_at: '2026-11-01T07:39:18.388Z'
id: FACT-SUBJECT-7002ADA5EC4F5A7E
type: fact
---
The payout of a hand-entered bond account: its setting matches the option the bond registry offers, coupons and maturities staying as the account's cash or paid out, and when paid out the pl-treasury-bonds connector follows each coupon or redemption with a withdrawal of the cash it brought on the same day.