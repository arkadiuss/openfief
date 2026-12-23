---
title: The context that asked is told of every request that ends without its change
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: When an approval request ends by a denial, an expiry, a later request or a withdrawal, the core must have the context that asked for it let go of what it holds for the request in the same transaction, and must leave the request as it was when that context fails.
rationale: A context may hold something for a request, such as an order's reservation, that nobody else knows to release. A job of the core ends what expired, since nothing else happens at an expiry.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decision D-244, docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T20:00:16.452Z'
semantic_inventory:
  - claim_key: CLAIM-96CB2BB0402A9762
    claim_text: When an approval request ends by a denial, an expiry, a later request or a withdrawal, the core must have the context that asked for it let go of what it holds for the request in the same transaction, and must leave the request as it was when that context fails
    role: condition
    status: missing
    span:
      start: 0
      end: 261
    subjects:
      - approval.end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c7d41854fa1c36d2272fa3c58424884645eb186aa81747057d91a7f5d2c599a9
logic_claims:
  - CLAIM-96CB2BB0402A9762
id: REQ-identity-approval-end-told
type: req
---
When an approval request ends by a denial, an expiry, a later request or a withdrawal, the core must have the context that asked for it let go of what it holds for the request in the same transaction, and must leave the request as it was when that context fails.

## Context

A context may hold something for a request, such as an order's reservation, that nobody else knows to release. A job of the core ends what expired, since nothing else happens at an expiry.

## Source

> Approvals expire.

D-244, docs/DESIGN.md.