---
title: Connector Books Maturities Like Coupons = true
status: active
text_ref: design-decisions:D-135#3
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:design-decisions-d-135-3
  - lane:strict
  - fact:property_value
fact_kind: property_value
subject_key: treasurybonds.payout
property_key: connector_books_maturities_like_coupons
canonical_key: kb-requirements-req-pl-treasury-bonds-books-maturities-md:treasurybonds.payout:connector_books_maturities_like_coupons:eq:true
operator: eq
value_type: bool
value_bool: true
claim_key: CLAIM-60A3E8B9D8A9F859
claim_text: The pl-treasury-bonds connector must book maturities as it books coupons
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:31:43.000Z'
id: FACT-PROP-pl-treasury-bonds-books-maturities
type: fact
---
