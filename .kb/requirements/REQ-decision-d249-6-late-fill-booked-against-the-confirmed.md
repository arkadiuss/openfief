---
title: A fill that arrives after its order's cancel is booked against what the broker confirmed filled.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#6
origin:
  kind: import
  ref: design-decisions:D-249#6
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fill that arrives after its order's cancel is booked against what the broker confirmed filled.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 862ac4f33387146cdb2bebd44da6aa9b884d7ad0696000938ed87c3b041c7a65
semantic_inventory:
  - claim_key: CLAIM-50D149699A2887DD
    claim_text: A fill that arrives after its order's cancel is booked against what the broker confirmed filled
    role: descriptive
    status: missing
    span:
      start: 0
      end: 95
logic_claims:
  - CLAIM-50D149699A2887DD
id: REQ-decision-d249-6-late-fill-booked-against-the-confirmed
type: req
---
A fill that arrives after its order's cancel is booked against what the broker confirmed filled.

## Context

Reason not stated beyond the decision's own text.

## Source

> A cancellation releases only what the broker confirms unfilled, and a fill that arrives after its order's cancel is booked against what the broker confirmed filled.

docs/DESIGN.md, D-249.