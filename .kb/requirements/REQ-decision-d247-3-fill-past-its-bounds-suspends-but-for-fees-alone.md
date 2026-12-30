---
title: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner; on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-247#3
approved_by: author, 2026-12-27
approval_ref: 'the author''s answer in the session of 2026-12-27: yes, firm, to the exception in both D-247 and D-236, word for word'
semantic_text: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner; on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either.
origin:
  kind: import
  ref: design-decisions:D-247#3
  approved_by: author, 2026-12-27
  recorded_at: '2026-12-30T11:42:45.000Z'
semantic_inventory:
  - claim_key: CLAIM-51A16890B946F47B
    claim_text: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 162
    subjects:
      - fiefs.fill_past_bounds
  - claim_key: CLAIM-F64EBB649634273A
    claim_text: a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner
    role: descriptive
    status: missing
    span:
      start: 164
      end: 361
    subjects:
      - fiefs.fill_past_bounds
  - claim_key: CLAIM-80A456BBCDFD34B2
    claim_text: on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either
    role: descriptive
    status: missing
    span:
      start: 363
      end: 481
    subjects:
      - fiefs.fill_past_bounds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3cadf594dbca441ab9445785b45bdfee9f711032e0380d3396697aabf2cf014d
logic_claims:
  - CLAIM-51A16890B946F47B
  - CLAIM-F64EBB649634273A
  - CLAIM-80A456BBCDFD34B2
id: REQ-decision-d247-3-fill-past-its-bounds-suspends-but-for-fees-alone
type: req
---
A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner; on an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

On 2026-12-27 the author added the last sentence to D-247: OpenFief can't trade on such an account, so its fees are judged by a rule the owner typed in. A fee above it says more of that rule than of the broker, so it is booked and told, and suspends nothing (D-291).

## Source

> A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief. A fill that passes its reservation by its fee alone, as when a broker charges its minimum fee on each part of an order, doesn't suspend the fief where the fee schedule explains the fee of each part: it is booked, and an attention item (D-130) tells the owner. On an account without a trading connection, a fee the owner's fee rule doesn't explain doesn't suspend the fief either (D-291).

docs/DESIGN.md, D-247.