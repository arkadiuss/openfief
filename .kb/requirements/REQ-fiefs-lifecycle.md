---
title: A fief moves only along P-24's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: A fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error; only an active fief reserves, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it.
tags:
  - control-plane
  - proposal:P-24
origin:
  kind: agent
  ref: Proposal P-24 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:26.977Z'
semantic_inventory:
  - claim_key: CLAIM-BC42E53933226935
    claim_text: A fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 130
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-3E20EFB76D975403
    claim_text: only an active fief reserves, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it
    role: normative
    status: missing
    span:
      start: 132
      end: 398
    subjects:
      - fiefs.lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6dd2686615df91ec96e2dbdf494ed18588e5c0ae8d9825361e1e786741d7aeb0
logic_claims:
  - CLAIM-BC42E53933226935
  - CLAIM-3E20EFB76D975403
id: REQ-fiefs-lifecycle
type: req
---
A fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error; only an active fief reserves, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it.

## Context

The behaviour follows proposal P-24 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A revoked fief can't sell. The revoke cancels working orders. A fill that arrives first is still booked. Then the holdings pass to the owner, outside any fief.
>
> Close still needs a settled budget and never forces a sale.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.