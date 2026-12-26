---
status: active
text_ref: docs/dev/docs.md#build-and-publishing
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-dev-docs-md-build-and-publishing
  - lane:strict
  - fact:property_value
fact_kind: property_value
subject_key: tooling.kibi_gate
operator: eq
value_type: bool
value_bool: true
title: The commit hook reuses the newest coverage report = true
property_key: commit_hook_reuses_newest_coverage_report
canonical_key: tooling.kibi_gate:commit_hook_reuses_newest_coverage_report:eq:true
claim_key: CLAIM-5D698AB02F11A723
claim_text: in the pre-commit hook it must reuse the newest report kept for the same kibi versions and patches whatever the .kb files hold, and say so
origin:
  kind: agent
  ref: 'The author''s answer to the coordinator session, 2026-12-25: yes, make both changes'
  recorded_at: '2026-12-25T14:16:33.147Z'
id: FACT-PROP-5D698AB02F11A723
type: fact
---
