---
title: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner.
status: closed
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-247#3
origin:
  kind: import
  ref: design-decisions:D-247#3
  approved_by: author, 2026-12-26
  recorded_at: '2026-12-26T15:01:40.000Z'
approved_by: author, 2026-12-26
semantic_text: A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner.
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
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d3ecdc91146c9a6b6a9f04cfad5b41eb49eb37e86c91deb30aaf29a52732ffe2
logic_claims:
  - CLAIM-51A16890B946F47B
  - CLAIM-F64EBB649634273A
approval_ref: the author's answer in the session of 2026-12-26, approving D-247's added sentence word for word
id: REQ-decision-d247-3-fill-past-its-bounds-suspends-but-for-explained-fees
type: req
---
A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief; a fill that passes its reservation by its fee alone, where the fee schedule explains the fee of each part of the order, is booked and doesn't suspend the fief, and an attention item tells the owner.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

On 2026-12-26 the author added the sentence on fees to D-247: a broker may charge its minimum fee on each part of an order while the reservation holds one, and that alone no longer suspends the fief.

## Source

> A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief. A fill that passes its reservation by its fee alone, as when a broker charges its minimum fee on each part of an order, doesn't suspend the fief where the fee schedule explains the fee of each part: it is booked, and an attention item (D-130) tells the owner.

docs/DESIGN.md, D-247.