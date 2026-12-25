---
title: An audit entry that waits for a minute raises the item
status: open
firmness: exploratory
tags:
  - attention
  - decision:D-211
semantic_text: An audit entry that has waited in the outbox for over a minute counts for the attention item of an audit log that is behind, however few attempts at it failed.
rationale: The gateway stops new orders after that minute, so the owner is told of the reason then and not only after five failures.
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:28:10.868Z'
semantic_inventory:
  - claim_key: CLAIM-CB7EF03DA7F5AFE4
    claim_text: An audit entry that has waited in the outbox for over a minute counts for the attention item of an audit log that is behind, however few attempts at it failed
    role: descriptive
    status: missing
    span:
      start: 0
      end: 158
    subjects:
      - attention.audit_entry_age
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 79b37d973773b838aa517f5936e8aa2cdbcab7729b9bdc52ca915e33aed2bf21
logic_claims:
  - CLAIM-CB7EF03DA7F5AFE4
id: REQ-attention-audit-entry-aged
type: req
---
An audit entry that has waited in the outbox for over a minute counts for the attention item of an audit log that is behind, however few attempts at it failed.

## Context

The gateway stops new orders after that minute, so the owner is told of the reason then and not only after five failures.

## Source

> **[D-211]** An append-only audit log records every change of state and every access event

docs/DESIGN.md, D-211, with the coordinator session's brief of 2026-12-25.