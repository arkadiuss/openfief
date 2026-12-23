---
title: An approval expires, by its kind's lifetime or the consumer's earlier end
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - P-84
semantic_text: An approval request, and an approval not used yet, must be refused from the moment of its expiry on, which must be the end of the lifetime the core is configured with for its kind or an earlier end the consumer names; a kind with no configured lifetime must name one.
rationale: D-244 says approvals expire, not when. P-84 proposes the lifetimes, among them the close of the session an order would trade in, which only the consumer can compute; the author has not decided them, so they are parameters with no default in the code.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:55.212Z'
semantic_inventory:
  - claim_key: CLAIM-35CB06618C73DFC4
    claim_text: An approval request, and an approval not used yet, must be refused from the moment of its expiry on, which must be the end of the lifetime the core is configured with for its kind or an earlier end the consumer names
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 216
    subjects:
      - approval.lifetime
  - claim_key: CLAIM-B6968AC15E1BC8EC
    claim_text: a kind with no configured lifetime must name one
    role: normative
    status: ontology_gap
    span:
      start: 218
      end: 266
    subjects:
      - approval.lifetime
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2fdfc0a0d6dda7e016659ed9cc0f71690eefe8e4e9a11ffd5772b6032b488c9b
logic_claims:
  - CLAIM-35CB06618C73DFC4
  - CLAIM-B6968AC15E1BC8EC
id: REQ-identity-approval-expires
type: req
---
An approval request, and an approval not used yet, must be refused from the moment of its expiry on, which must be the end of the lifetime the core is configured with for its kind or an earlier end the consumer names; a kind with no configured lifetime must name one.

## Context

D-244 says approvals expire, not when. P-84 proposes the lifetimes, among them the close of the session an order would trade in, which only the consumer can compute; the author has not decided them, so they are parameters with no default in the code.

## Source

> Approvals expire.

D-244, docs/DESIGN.md. P-84, docs/proposals, not decided.