---
title: An approval expires, by its kind's lifetime or the consumer's earlier end
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: An approval request, and an approval not used yet, must be refused from the moment of its expiry on, which must be the end of the lifetime the core is configured with for its kind or an earlier end the consumer names; a kind with no configured lifetime must name one.
rationale: D-276 says how long each kind lives. The close of the session an order would trade in is the consumer's to compute, and the consumers name their kinds, so the values are parameters with no default in the code.
origin:
  kind: agent
  ref: design-decisions, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T21:39:40.787Z'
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
pair_reviews:
  - with: REQ-decision-d244-3-approvals-expire
    verdict: no_conflict
    separated_by: 'when an approval expires and from which moment it is refused, against: the author''s own words that it does expire; the first says how the second is met'
    claims:
      - claim_key: CLAIM-35CB06618C73DFC4
      - claim_key: CLAIM-B6968AC15E1BC8EC
      - claim_key: CLAIM-7197CFEA914AC60F
    origin:
      kind: agent
      ref: 'The author''s answer to the coordinator, 2026-12-24: "Yes, no conflict" to the four approval pairs'
      approved_by: author, 2026-12-24
---
An approval request, and an approval not used yet, must be refused from the moment of its expiry on, which must be the end of the lifetime the core is configured with for its kind or an earlier end the consumer names; a kind with no configured lifetime must name one.

## Context

D-276 says how long each kind lives. The close of the session an order would trade in is the consumer's to compute, and the consumers name their kinds, so the values are parameters with no default in the code.

## Source

> Approvals expire.
>
> How long an approval request lives depends on what it asks.

D-244 and D-276, docs/DESIGN.md.