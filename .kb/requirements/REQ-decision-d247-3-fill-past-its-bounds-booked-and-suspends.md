---
title: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief.
status: closed
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-247#3
origin:
  kind: import
  ref: design-decisions:D-247#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e2bec78880c002942f2c805dd9e426d2ddf63b454494f1c0e7620d46226ca91
semantic_inventory:
  - claim_key: CLAIM-51A16890B946F47B
    claim_text: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 162
logic_claims:
  - CLAIM-51A16890B946F47B
id: REQ-decision-d247-3-fill-past-its-bounds-booked-and-suspends
type: req
---
A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief.

## Context

Reason not stated beyond the decision's own text.

## Source

> A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief.

docs/DESIGN.md, D-247.

## Why this changed

The author decided in D-247 that such a fill is still booked and suspends the fief, and added a sale of more than the fief holds. The exploratory requirement called every one of them a lease breach, which the decision doesn't say.