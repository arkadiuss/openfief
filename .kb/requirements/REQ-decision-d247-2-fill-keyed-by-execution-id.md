---
title: A fill is keyed by the broker's execution ID, so a repeat changes nothing.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-247#2
origin:
  kind: import
  ref: design-decisions:D-247#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fill is keyed by the broker's execution ID, so a repeat changes nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 123f3661e2349a4ba7cb3ae40b367a57083c88424fa7b201d6ce6e829e88bb7f
semantic_inventory:
  - claim_key: CLAIM-3BE1D79E5C076B6B
    claim_text: A fill is keyed by the broker's execution ID, so a repeat changes nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 73
logic_claims:
  - CLAIM-3BE1D79E5C076B6B
id: REQ-decision-d247-2-fill-keyed-by-execution-id
type: req
---
A fill is keyed by the broker's execution ID, so a repeat changes nothing.

## Context

Reason not stated beyond the decision's own text.

## Source

> A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing.

docs/DESIGN.md, D-247.

## Why this changed

The author decided in D-247 what the exploratory requirement recorded from the design session's ruling: a fill is keyed by the broker's execution ID and a repeat changes nothing. The decision replaces the ruling.