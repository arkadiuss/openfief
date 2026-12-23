---
title: An intent books every fill the broker reports, and one past its limit, its order or its reservation raises a lease breach
status: open
firmness: exploratory
semantic_text: An intent books every fill the broker reports; a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a lease breach.
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:39.999Z'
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
  - claim_key: CLAIM-286669DF87B136B1
    claim_text: a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a lease breach
    role: descriptive
    status: missing
    span:
      start: 47
      end: 180
    subjects:
      - execution.fills
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fa042a4609d136bdc586443ac896fe33dc667c38670f38c0650d7c3422b89208
logic_claims:
  - CLAIM-9BD9AE7C3EB462BD
  - CLAIM-286669DF87B136B1
id: REQ-execution-fills-within-order
type: req
---
An intent books every fill the broker reports; a fill past the limit price, or larger than its order's remaining units or its reservation, is still booked and raises a lease breach.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A fill is the broker's fact. A fill whose cost plus fee exceeds what's left of its reservation, a fill priced past its limit, or a fill larger than its order's remaining units is booked, not refused. Commit returns a breach outcome rather than an error, and the fief moves to suspended.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.