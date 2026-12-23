---
title: A cancellation releases only what the broker confirms unfilled.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#5
origin:
  kind: import
  ref: design-decisions:D-249#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A cancellation releases only what the broker confirms unfilled.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c5b75c40d06951fa6e49692059816d73fc01f7019ec5349fabc842df5e0038e3
semantic_inventory:
  - claim_key: CLAIM-B661AD0017F8A6D0
    claim_text: A cancellation releases only what the broker confirms unfilled
    role: descriptive
    status: missing
    span:
      start: 0
      end: 62
logic_claims:
  - CLAIM-B661AD0017F8A6D0
id: REQ-decision-d249-5-cancel-releases-only-the-confirmed-unfilled
type: req
---
A cancellation releases only what the broker confirms unfilled.

## Context

Reason not stated beyond the decision's own text.

## Source

> A cancellation releases only what the broker confirms unfilled, and a fill that arrives after its order's cancel is booked against what the broker confirmed filled.

docs/DESIGN.md, D-249.