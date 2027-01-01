---
title: A review is kept and never written over
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-298
semantic_text: A wake must have at most one review, which the store must never change or delete, also when the wake is forgotten, and a wake without a review must be told from one with it.
rationale: 'D-298 says reviews are kept and never overwritten and that a wake without one shows as that. This requirement is exploratory: how long reviews are kept is the implementation''s reading, for the author to confirm.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:07:27.000Z'
semantic_inventory:
  - claim_key: CLAIM-6D41FCE6CA50A602
    claim_text: A wake must have at most one review, which the store must never change or delete, also when the wake is forgotten
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 113
    subjects:
      - orchestration.review_store
  - claim_key: CLAIM-F3F70E0C56AACE0F
    claim_text: a wake without a review must be told from one with it
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 172
    subjects:
      - orchestration.review_store
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d47e9e9ca0103681bcfefdc666b5cb9ace0881f2ff5828806db40c5032912997
logic_claims:
  - CLAIM-6D41FCE6CA50A602
  - CLAIM-F3F70E0C56AACE0F
id: REQ-orchestration-review-kept
type: req
---
A wake must have at most one review, which the store must never change or delete, also when the wake is forgotten, and a wake without a review must be told from one with it.

## Context

D-298 says reviews are kept and never overwritten and that a wake without one shows as that. This requirement is exploratory: how long reviews are kept is the implementation's reading, for the author to confirm.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.