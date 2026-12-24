---
title: Audit Chain Link
status: active
fact_kind: subject
subject_key: audit.chain_link
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:15.394Z'
id: FACT-SUBJECT-AUDIT-CHAIN-LINK
type: fact
---
What an entry of the audit log carries to chain it: the hash of the entry before it, its own hash and the encoding both are made over. Not how writers take turns (audit.chain_writers), nor the check of the chain (audit.chain_check).