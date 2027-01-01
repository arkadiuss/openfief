---
title: Coupon Keyed Per Lot And Coupon Date = true
status: active
text_ref: design-decisions:D-143#4
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:design-decisions-d-143-4
  - lane:strict
  - fact:property_value
fact_kind: property_value
subject_key: plugins.treasury_bonds
property_key: coupon_keyed_per_lot_and_coupon_date
canonical_key: kb-requirements-req-pl-treasury-bonds-coupons-keyed-per-lot-and-date-md:plugins.treasury_bonds:coupon_keyed_per_lot_and_coupon_date:eq:true
operator: eq
value_type: bool
value_bool: true
claim_key: CLAIM-A07E1D7B12DDC88A
claim_text: The pl-treasury-bonds connector must key each coupon it books per lot and coupon date, so a sync stays idempotent
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:31:43.000Z'
id: FACT-PROP-pl-treasury-bonds-coupons-keyed-per-lot-and-date
type: fact
---
