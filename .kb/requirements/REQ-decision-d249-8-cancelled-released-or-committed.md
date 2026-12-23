---
title: A cancelled order with nothing filled has its reservation released; the filled part of any other becomes the cost of lots and the rest is released.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#8
origin:
  kind: import
  ref: design-decisions:D-249#8
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A cancelled order with nothing filled has its reservation released; the filled part of any other becomes the cost of lots and the rest is released.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 076de95582cab65dd67cc3ecf18ce21453dcc28d70a68a77885eddac8322ff9a
semantic_inventory:
  - claim_key: CLAIM-EDE35F3FC3CED081
    claim_text: A cancelled order with nothing filled has its reservation released
    role: descriptive
    status: missing
    span:
      start: 0
      end: 66
    subjects:
      - execution.cancelled_order_end
  - claim_key: CLAIM-1591B02B220EE116
    claim_text: the filled part of any other becomes the cost of lots and the rest is released
    role: descriptive
    status: missing
    span:
      start: 68
      end: 146
    subjects:
      - execution.cancelled_order_end
logic_claims:
  - CLAIM-EDE35F3FC3CED081
  - CLAIM-1591B02B220EE116
id: REQ-decision-d249-8-cancelled-released-or-committed
type: req
---
A cancelled order with nothing filled has its reservation released; the filled part of any other becomes the cost of lots and the rest is released.

## Context

Reason not stated beyond the decision's own text.

## Source

> cancelled --> released: nothing filled
> cancelled --> committed: the filled part becomes the cost of lots, the rest is released

docs/DESIGN.md, D-249.