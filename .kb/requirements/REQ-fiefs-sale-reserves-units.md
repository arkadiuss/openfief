---
title: A sale reserves its fee and its units, and one whose fee its proceeds and what is available cannot pay is refused
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-13
semantic_text: A sale reserves its fee and the units it sells, so two sales never sell the same units, and a sale whose fee is more than its proceeds at its limit plus what is available is refused when it reserves.
origin:
  kind: agent
  ref: Proposal P-13 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:34.931Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 925215f138d2537abc3ae0a71514c5ddc8829031967f37313e9ba1da5bab2cd9
semantic_inventory:
  - claim_key: CLAIM-DC90F1FE7561576E
    claim_text: A sale reserves its fee and the units it sells, so two sales never sell the same units, and a sale whose fee is more than its proceeds at its limit plus what is available is refused when it reserves
    role: normative
    status: missing
    span:
      start: 0
      end: 198
    subjects:
      - fiefs.sale_reservation
logic_claims:
  - CLAIM-DC90F1FE7561576E
id: REQ-fiefs-sale-reserves-units
type: req
---
A sale reserves its fee and the units it sells, so two sales never sell the same units, and a sale whose fee is more than its proceeds at its limit plus what is available is refused when it reserves.

## Context

The behaviour follows proposal P-13 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A sell reserves its fee AND the units it sells, so two concurrent sells can't sell the same units.
>
> A sale whose fee exceeds its proceeds plus what's available is refused when the intent reserves; at fill time it's a fact and is booked.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.