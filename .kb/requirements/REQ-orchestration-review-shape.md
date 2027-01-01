---
title: A review has the parts of D-298 within limits
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-298
semantic_text: A review must have the parts of D-298, with each text and list within its limit and without control characters, and one that is not must be refused with a text that says which part it is.
rationale: 'A review''s texts are the agent''s and untrusted, and the owner reads them. This requirement is exploratory: the limits are the implementation''s, for the author to confirm or change.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T16:49:26.000Z'
semantic_inventory:
  - claim_key: CLAIM-007DC3ACB787BA71
    claim_text: A review must have the parts of D-298, with each text and list within its limit and without control characters, and one that is not must be refused with a text that says which part it is
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 186
    subjects:
      - orchestration.review_shape
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 049dc70c499b65455b2cf219752f125778787298067b1a059900d0f00c7ddd7f
logic_claims:
  - CLAIM-007DC3ACB787BA71
id: REQ-orchestration-review-shape
type: req
---
A review must have the parts of D-298, with each text and list within its limit and without control characters, and one that is not must be refused with a text that says which part it is.

## Context

A review's texts are the agent's and untrusted, and the owner reads them. This requirement is exploratory: the limits are the implementation's, for the author to confirm or change.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.