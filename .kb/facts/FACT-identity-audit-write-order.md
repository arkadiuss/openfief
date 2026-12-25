---
title: The order the audit log is written in
status: active
fact_kind: subject
subject_key: identity.audit_write_order
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:39.611Z'
id: FACT-identity-audit-write-order
type: fact
---
In which sequence the entries that wait in the outbox, one job each, are appended to the hash chain, also after some of them failed.