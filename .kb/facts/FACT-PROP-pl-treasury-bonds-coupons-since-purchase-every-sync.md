---
title: Books Every Coupon Since Purchase Each Sync = true
status: active
text_ref: design-decisions:D-143#3
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:design-decisions-d-143-3
  - lane:strict
  - fact:property_value
fact_kind: property_value
subject_key: plugins.treasury_bonds
property_key: books_every_coupon_since_purchase_each_sync
canonical_key: kb-requirements-req-pl-treasury-bonds-coupons-since-purchase-every-sync-md:plugins.treasury_bonds:books_every_coupon_since_purchase_each_sync:eq:true
operator: eq
value_type: bool
value_bool: true
claim_key: CLAIM-DC8A47772317AF4C
claim_text: On every sync, the pl-treasury-bonds connector must book every coupon due since each lot's purchase
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:31:43.000Z'
id: FACT-PROP-pl-treasury-bonds-coupons-since-purchase-every-sync
type: fact
---
