---
title: The context that asked is told once of every request that ends without its change
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must have the context that asked for an approval let go, once, of what it holds for a request that ends by a denial, an expiry, a later request or a withdrawal.
rationale: A context may hold something for a request, such as an order's reservation, that nobody else knows to release. A job of the core ends what expired, since nothing else happens at an expiry.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:33.230Z'
semantic_inventory:
  - claim_key: CLAIM-F6F3DDD380760C78
    claim_text: The core must have the context that asked for an approval let go, once, of what it holds for a request that ends by a denial, an expiry, a later request or a withdrawal
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - approval.end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f998c5e9fa5d8dbd6fb56d0d6d1faa67be25b6a14767aa03058e996e2225983d
logic_claims:
  - CLAIM-F6F3DDD380760C78
id: REQ-identity-approval-end-told
type: req
---
The core must have the context that asked for an approval let go, once, of what it holds for a request that ends by a denial, an expiry, a later request or a withdrawal.

## Context

A context may hold something for a request, such as an order's reservation, that nobody else knows to release. A job of the core ends what expired, since nothing else happens at an expiry.

## Source

> Approvals expire.

D-244, docs/DESIGN.md.