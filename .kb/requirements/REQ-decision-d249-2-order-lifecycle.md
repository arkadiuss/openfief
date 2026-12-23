---
title: A routed order is working, partially filled, filled or cancelled as the broker accepts it, fills it or confirms its cancel, and a filled order's fills are committed to the ledger and then reconciled.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#2
origin:
  kind: import
  ref: design-decisions:D-249#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A routed order is working, partially filled, filled or cancelled as the broker accepts it, fills it or confirms its cancel, and a filled order's fills are committed to the ledger and then reconciled.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f8c1cad88f8dd6b044d01f56dcdc4f5ff6b9ff1e70f98be13bb16051b94272f6
semantic_inventory:
  - claim_key: CLAIM-3B6E677704470812
    claim_text: A routed order is working, partially filled, filled or cancelled as the broker accepts it, fills it or confirms its cancel, and a filled order's fills are committed to the ledger and then reconciled
    role: descriptive
    status: missing
    span:
      start: 0
      end: 198
logic_claims:
  - CLAIM-3B6E677704470812
id: REQ-decision-d249-2-order-lifecycle
type: req
---
A routed order is working, partially filled, filled or cancelled as the broker accepts it, fills it or confirms its cancel, and a filled order's fills are committed to the ledger and then reconciled.

## Context

Reason not stated beyond the decision's own text.

## Source

> routed --> working: broker accepts; routed --> cancelled: kill or expiry, cancel confirmed before acceptance; working --> partial: partial fill; partial --> partial: further partial fill; working --> filled: complete fill; partial --> filled: final fill; working --> cancelled: agent cancel, kill or expiry; partial --> cancelled: remainder cancelled; filled --> committed: reservation becomes the cost of lots; committed --> reconciled: matches broker

docs/DESIGN.md, D-249.