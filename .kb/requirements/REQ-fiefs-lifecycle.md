---
title: A fief moves only along P-24's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: 'A fief moves only along the edges of P-24''s lifecycle diagram, and every other transition is refused with a typed transition error; only an active fief reserves, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over stays an operation in revoked that runs only once every one of the fief''s orders is confirmed done: cancelled, filled or reconciled and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.'
tags:
  - control-plane
  - proposal:P-24
origin:
  kind: agent
  ref: Proposal P-24 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23; design session rulings on the implementer's questions about late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:38:40.832Z'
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
    status: ontology_gap
    span:
      start: 132
      end: 398
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-AFFE7C17B800A0A8
    claim_text: 'the hand-over stays an operation in revoked that runs only once every one of the fief''s orders is confirmed done: cancelled, filled or reconciled and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt'
    role: descriptive
    status: missing
    span:
      start: 400
      end: 641
    subjects:
      - fiefs.lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ec0a50c50b61a9747fd8e04a4822f9a5e184fb3fb70616a2ec5d4445f6776a7d
logic_claims:
  - CLAIM-BC42E53933226935
  - CLAIM-3E20EFB76D975403
  - CLAIM-AFFE7C17B800A0A8
id: REQ-fiefs-lifecycle
type: req
---
A fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error; only an active fief reserves, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over stays an operation in revoked that runs only once every one of the fief's orders is confirmed done: cancelled, filled or reconciled and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.

## Context

The behaviour follows proposal P-24 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A revoked fief can't sell. The revoke cancels working orders. A fill that arrives first is still booked. Then the holdings pass to the owner, outside any fief.
>
> Close still needs a settled budget and never forces a sale.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.

> Hand-over stays an operation in revoked. It runs only once every one of the fief's orders is confirmed cancelled or filled; otherwise it's refused. It's idempotent and records HandedOverAt, a time passed in (no wall clock in domain code).

Design session rulings on the implementer's questions about late fills and the hand-over, 2026-12-23.