---
title: An intent books every fill the broker reports, and one past its limit, its order or its reservation raises a breach that suspends the fief
status: closed
firmness: exploratory
semantic_text: An intent books every fill the broker reports; a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a breach that suspends the fief.
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:55.766Z'
semantic_inventory:
  - claim_key: CLAIM-9BD9AE7C3EB462BD
    claim_text: An intent books every fill the broker reports
    role: descriptive
    status: missing
    span:
      start: 0
      end: 45
    subjects:
      - execution.fills
  - claim_key: CLAIM-9A3C867E3E0DECC7
    claim_text: a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a breach that suspends the fief
    role: descriptive
    status: missing
    span:
      start: 47
      end: 197
    subjects:
      - execution.fills
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: afde5bec6d6e5517da67f8f4b69478d011af502a23ada897dd39ce3ca598c41f
logic_claims:
  - CLAIM-9BD9AE7C3EB462BD
  - CLAIM-9A3C867E3E0DECC7
id: REQ-execution-fills-within-order
type: req
---
An intent books every fill the broker reports; a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a lease breach.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
