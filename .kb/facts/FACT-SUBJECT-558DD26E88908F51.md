---
title: Treasurybonds Maturities
status: active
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
subject_key: treasurybonds.maturities
canonical_key: treasurybonds.maturities
claim_key: CLAIM-BFD06C525C565366
claim_text: The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once.
origin:
  kind: agent
  recorded_at: '2026-11-01T07:45:19.473Z'
id: FACT-SUBJECT-558DD26E88908F51
type: fact
---
Definition not stated: the subject treasurybonds.maturities is named by requirement REQ-treasurybonds-maturity-redemption, which links to the subject fact FACT-SUBJECT-558DD26E88908F51 through constrains. The people who own that source can say what it is in the product and what it is not.