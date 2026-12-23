---
title: Nothing a fief asks for takes its usage past its lease, and a fill that does is booked with a breach
status: open
firmness: exploratory
semantic_text: Nothing a fief asks for, a reservation, a sale or a lease change, may take its usage past its lease, and such a request is refused; a fill that does take it past is booked and raises a breach.
tags:
  - control-plane
  - proposal:P-12
  - proposal:P-13
origin:
  kind: agent
  ref: Proposals P-12 and P-13 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:50.422Z'
semantic_inventory:
  - claim_key: CLAIM-42B213AA1E633C58
    claim_text: Nothing a fief asks for, a reservation, a sale or a lease change, may take its usage past its lease, and such a request is refused
    role: descriptive
    status: missing
    span:
      start: 0
      end: 130
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-2A49489243F1A940
    claim_text: a fill that does take it past is booked and raises a breach
    role: descriptive
    status: missing
    span:
      start: 132
      end: 191
    subjects:
      - fiefs.lease_usage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d66eeb421f3a048d10eea074ed039cc8470743ced628bbe85bba8079b4a1a59b
logic_claims:
  - CLAIM-42B213AA1E633C58
  - CLAIM-2A49489243F1A940
id: REQ-fiefs-lease-within-limit
type: req
---
Nothing a fief asks for, a reservation, a sale or a lease change, may take its usage past its lease, and such a request is refused; a fill that does take it past is booked and raises a breach.

## Context

The behaviour follows proposals P-12 and P-13 of docs/proposals/control-plane.md, which are not decisions; the design session answered the implementer's questions on them and is updating them. This requirement is exploratory, records no approval, and stands only until the author decides them, when it is confirmed, changed or closed. Reason not stated beyond the proposals' own text.

## Source

> A fill is the broker's fact. A fill whose cost plus fee exceeds what's left of its reservation, a fill priced past its limit, or a fill larger than its order's remaining units is booked, not refused.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.