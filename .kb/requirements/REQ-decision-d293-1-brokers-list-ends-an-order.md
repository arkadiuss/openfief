---
title: Where the broker's own list has shown an order finished for longer than the allowance for an event in flight, the gateway ends the order from the list, at the filled quantity the list gives.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-293#1
origin:
  kind: import
  ref: design-decisions:D-293#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: Where the broker's own list has shown an order finished for longer than the allowance for an event in flight, the gateway ends the order from the list, at the filled quantity the list gives.
semantic_inventory:
  - claim_key: CLAIM-E76C125D706B5341
    claim_text: Where the broker's own list has shown an order finished for longer than the allowance for an event in flight, the gateway ends the order from the list, at the filled quantity the list gives
    role: descriptive
    status: missing
    span:
      start: 0
      end: 189
    subjects:
      - execution.end_from_the_list
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2363f0bc995822a637ba1a119cd20bdec7569bc6303969a6c8a7ba429091c876
logic_claims:
  - CLAIM-E76C125D706B5341
id: REQ-decision-d293-1-brokers-list-ends-an-order
type: req
---
Where the broker's own list has shown an order finished for longer than the allowance for an event in flight, the gateway ends the order from the list, at the filled quantity the list gives.

## Context

Reason not stated beyond the decision's own text.

## Source

> Where that list has shown an order finished for longer than the allowance for an event in flight (D-286), the gateway ends the order from the list, at the filled quantity the list gives.

docs/DESIGN.md, D-293.