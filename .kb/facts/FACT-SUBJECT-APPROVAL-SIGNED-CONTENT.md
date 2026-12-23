---
title: Approval Signed Content
status: active
fact_kind: subject
subject_key: approval.signed_content
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:34.996Z'
id: FACT-SUBJECT-APPROVAL-SIGNED-CONTENT
type: fact
---
What the owner's passkey signs for an approval: the hash of the request's ID, kind, subject, content, times and a nonce. Not who may sign (approval.approver), nor what is kept afterwards (approval.evidence).