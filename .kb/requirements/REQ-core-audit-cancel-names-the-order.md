---
title: A cancel's audit entry names its order
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: The audit entry of a cancel names the intent, or for an order whose intent isn't stored the account and the reference that the broker has of the order.
rationale: An order can be open at the broker while the core has no row of it, as after an older database was restored. The entry named nothing then.
origin:
  kind: agent
  ref: Coordinator session's brief of small corrections after a review of the order gateway, 2026-12-25
  recorded_at: '2026-12-25T14:58:21.314Z'
semantic_inventory:
  - claim_key: CLAIM-6FAAFEA0C919DD94
    claim_text: The audit entry of a cancel names the intent, or for an order whose intent isn't stored the account and the reference that the broker has of the order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 150
    subjects:
      - core.audit_cancel_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ee983d3ff32703778a107018f7906f3a8cfd1c62f46df7a0eb515c851afd4b08
logic_claims:
  - CLAIM-6FAAFEA0C919DD94
id: REQ-core-audit-cancel-names-the-order
type: req
---
The audit entry of a cancel names the intent, or for an order whose intent isn't stored the account and the reference that the broker has of the order.

## Context

An order can be open at the broker while the core has no row of it, as after an older database was restored. The entry named nothing then.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID

docs/DESIGN.md, D-250, with the coordinator session's brief of 2026-12-25.