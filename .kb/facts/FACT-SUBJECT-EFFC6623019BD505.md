---
title: Treasurybonds Payouts
status: archived
text_ref: docs/DESIGN.md#D-135
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-design-md-d-135
  - lane:strict
  - fact:subject
  - vocabulary:new-subject
fact_kind: subject
subject_key: treasurybonds.payouts
canonical_key: treasurybonds.payouts
claim_key: CLAIM-AFAAD7E29165A446
claim_text: When an account's payout setting pays out what fell due on a coupon's or redemption's day, the pl-treasury-bonds connector must follow it with a withdrawal of the cash it brought on the same day, keyed after it.
origin:
  kind: agent
  recorded_at: '2026-11-01T07:45:28.094Z'
id: FACT-SUBJECT-EFFC6623019BD505
type: fact
part_of:
  - treasurybonds.payout
---
The withdrawal the pl-treasury-bonds connector follows a coupon's or redemption's payout with, of the cash it brought on the same day. It is a part of treasurybonds.payout, which covers the account's payout setting.