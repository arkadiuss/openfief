---
title: A fill is booked whole, its fee netted against its own proceeds.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-247#1
origin:
  kind: import
  ref: design-decisions:D-247#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fill is booked whole, its fee netted against its own proceeds.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2cd5ec7769a837a10990ceca24a0e6fc361732e04d49b53fee087ecba6921fc6
semantic_inventory:
  - claim_key: CLAIM-0613DB946BC74133
    claim_text: A fill is booked whole, its fee netted against its own proceeds
    role: descriptive
    status: missing
    span:
      start: 0
      end: 63
logic_claims:
  - CLAIM-0613DB946BC74133
id: REQ-decision-d247-1-fill-booked-whole-net-of-its-fee
type: req
---
A fill is booked whole, its fee netted against its own proceeds.

## Context

Reason not stated beyond the decision's own text.

## Source

> A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing.

docs/DESIGN.md, D-247.