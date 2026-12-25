---
title: The audit log says which session asked
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: When the owner asked for a change that needs their approval, the audit log's entry of the request must name the session they asked in by its ID, and never by its token.
rationale: The use cases took the session's ID and dropped it, so the log said that the core itself had asked.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T17:03:43.548Z'
semantic_inventory:
  - claim_key: CLAIM-34BF3F037A73692B
    claim_text: When the owner asked for a change that needs their approval, the audit log's entry of the request must name the session they asked in by its ID, and never by its token
    role: condition
    status: missing
    span:
      start: 0
      end: 167
    subjects:
      - approval.asker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 86a2938601e70a618f78a3e01cb30e51425b621e40916ca3f768c845c9ccce2b
logic_claims:
  - CLAIM-34BF3F037A73692B
id: REQ-identity-approval-asker
type: req
---
When the owner asked for a change that needs their approval, the audit log's entry of the request must name the session they asked in by its ID, and never by its token.

## Context

The use cases took the session's ID and dropped it, so the log said that the core itself had asked.

## Source

> Log it as identity's other entries do (never the session's secret)

Coordinator session's brief after the security review of the fief approvals, 2026-12-24.