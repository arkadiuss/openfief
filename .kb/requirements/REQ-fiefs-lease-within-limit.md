---
title: Nothing a fief asks for takes its usage past its lease, and a fill that does is booked with a breach
status: open
firmness: exploratory
semantic_text: Nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused; a fill that does take it past is booked and raises a breach.
tags:
  - control-plane
  - proposal:P-12
  - proposal:P-13
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:31:25.031Z'
semantic_inventory:
  - claim_key: CLAIM-21B0C8388D58CD6F
    claim_text: Nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused
    role: descriptive
    status: missing
    span:
      start: 0
      end: 172
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-2A49489243F1A940
    claim_text: a fill that does take it past is booked and raises a breach
    role: descriptive
    status: missing
    span:
      start: 174
      end: 233
    subjects:
      - fiefs.lease_usage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 692ee1ad9d2301933ec49a63a7b78189bcf69036323d7ce56f62179bfb96d5e2
logic_claims:
  - CLAIM-21B0C8388D58CD6F
  - CLAIM-2A49489243F1A940
id: REQ-fiefs-lease-within-limit
type: req
rationale: Reason not stated
---
Nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused; a fill that does take it past is booked and raises a breach.

## Context

Reason not stated

## Source

> A buy reserves its own fee plus the estimated exit fee, from a fee schedule passed into the domain.
>
> A fill is the broker's fact. A fill whose cost plus fee exceeds what's left of its reservation, a fill priced past its limit, or a fill larger than its order's remaining units is booked, not refused.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.
