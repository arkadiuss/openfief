---
title: Treasurybonds Index Sync
status: active
text_ref: docs/DESIGN.md#D-9
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-design-md-d-9
  - lane:strict
  - fact:subject
  - vocabulary:new-subject
fact_kind: subject
subject_key: treasurybonds.index_sync
canonical_key: treasurybonds.index_sync
claim_key: CLAIM-AC67F05C8073EC6D
claim_text: A pl-treasury-bonds connector sync must deliver, after its watermark, each final monthly CPI reading and, for each month whose reference-rate day is over, the NBP reference rate in force on that day, each dated on its month's first day, and return the last month of each as its watermark.
origin:
  kind: agent
  recorded_at: '2026-10-29T03:56:47.143Z'
id: FACT-SUBJECT-C38DC96D03DBD013
type: fact
---
Definition not stated: the subject treasurybonds.index_sync is named by requirements REQ-treasurybonds-cpi-first-sync-start, REQ-treasurybonds-cpi-years-per-sync, REQ-treasurybonds-index-sync, REQ-treasurybonds-reference-rate-rule, which link to the subject fact FACT-SUBJECT-C38DC96D03DBD013 through constrains. The people who own that source can say what it is in the product and what it is not.