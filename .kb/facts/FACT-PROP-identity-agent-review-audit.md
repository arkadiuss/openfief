---
title: Review Written Names Fief Wake And Version Without Text = true
status: active
fact_kind: property_value
subject_key: identity.audit_entry
property_key: review_written_names_fief_wake_and_version_without_text
operator: eq
value_type: bool
value_bool: true
canonical_key: kb-requirements-req-identity-agent-review-audit-md:identity.audit_entry:review_written_names_fief_wake_and_version_without_text:eq:true
claim_key: CLAIM-7D4D187D1621F64D
claim_text: Writing a review must enter the fief, the wake and the thesis version in the audit log in the same transaction, and never its text
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T22:24:31.000Z'
id: FACT-PROP-identity-agent-review-audit
type: fact
---
The audit entry of a written review names the fief, the wake and the thesis version, is made in the transaction that stores the review, and has no word of its text.