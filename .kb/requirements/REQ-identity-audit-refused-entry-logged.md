---
title: The core's log says why an audit entry is refused
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-211
semantic_text: When the audit log refuses an entry for what it says, the core logs an error once after each start with the job's ID, the database's error code and the constraint's name, and nothing of the entry.
rationale: The attention item sends the owner to the core's log for the reason.
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:37.786Z'
semantic_inventory:
  - claim_key: CLAIM-CCF4F089883AB008
    claim_text: When the audit log refuses an entry for what it says, the core logs an error once after each start with the job's ID, the database's error code and the constraint's name, and nothing of the entry
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 195
    subjects:
      - identity.audit_refused_reason
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f0141aaaa4efe35f80c1177fcb9846d0510e25be11899478ff5e3fd1f5a8164b
logic_claims:
  - CLAIM-CCF4F089883AB008
id: REQ-identity-audit-refused-entry-logged
type: req
---
When the audit log refuses an entry for what it says, the core logs an error once after each start with the job's ID, the database's error code and the constraint's name, and nothing of the entry.

## Context

The attention item sends the owner to the core's log for the reason.

## Source

> **[D-211]** An append-only audit log records every change of state and every access event

docs/DESIGN.md, D-211, with the coordinator session's findings of 2026-12-25.