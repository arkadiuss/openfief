---
title: The audit log is written in the order of its jobs
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-211
semantic_text: The core writes the waiting audit entries in the order of their jobs' IDs, and writes none after one that can't be written now, so the audit log has two changes of the same record in the order they were made.
rationale: Later entries overtook one whose write had failed, and whoever read the log or rebuilt the records from it saw what never happened, such as an order sent twice.
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:57.627Z'
semantic_inventory:
  - claim_key: CLAIM-54B4C1AF97C46755
    claim_text: The core writes the waiting audit entries in the order of their jobs' IDs, and writes none after one that can't be written now, so the audit log has two changes of the same record in the order they were made
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 207
    subjects:
      - identity.audit_write_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9b01ba223194e77c7b6fec762c10a0eae6a5d7be896cafca8e97abbbd37a2e5a
logic_claims:
  - CLAIM-54B4C1AF97C46755
id: REQ-identity-audit-log-in-order
type: req
---
The core writes the waiting audit entries in the order of their jobs' IDs, and writes none after one that can't be written now, so the audit log has two changes of the same record in the order they were made.

## Context

Later entries overtook one whose write had failed, and whoever read the log or rebuilt the records from it saw what never happened, such as an order sent twice.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself

docs/DESIGN.md, D-250, with the coordinator session's brief of 2026-12-25.