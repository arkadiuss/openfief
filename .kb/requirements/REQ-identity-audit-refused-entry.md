---
title: An audit entry the log refuses holds up no other
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-211
semantic_text: An audit entry that the log refuses for what it says holds up no other entry, stays in the outbox and is tried again every minute, and counts as waiting until it is written.
rationale: It would be refused again each time, and everything after it would never be written. Dropping it would lose the record of a change that was made.
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:28:06.844Z'
semantic_inventory:
  - claim_key: CLAIM-7EF4642517E400AD
    claim_text: An audit entry that the log refuses for what it says holds up no other entry, stays in the outbox and is tried again every minute, and counts as waiting until it is written
    role: descriptive
    status: missing
    span:
      start: 0
      end: 172
    subjects:
      - identity.audit_refused_entry
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ce0eb6cc9726cd0cd933db7a9a7ede881e01d2276cadab9e61643ad09ef9028e
logic_claims:
  - CLAIM-7EF4642517E400AD
id: REQ-identity-audit-refused-entry
type: req
---
An audit entry that the log refuses for what it says holds up no other entry, stays in the outbox and is tried again every minute, and counts as waiting until it is written.

## Context

It would be refused again each time, and everything after it would never be written. Dropping it would lose the record of a change that was made.

## Source

> **[D-211]** An append-only audit log records every change of state and every access event

docs/DESIGN.md, D-211, with the coordinator session's brief of 2026-12-25.