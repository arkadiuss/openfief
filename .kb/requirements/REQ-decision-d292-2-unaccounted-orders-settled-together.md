---
title: Unaccounted orders for the same instrument on one account are settled together in one step.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-292#2
origin:
  kind: import
  ref: design-decisions:D-292#2
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T19:54:25.000Z'
approved_by: author, 2026-12-24
semantic_text: Unaccounted orders for the same instrument on one account are settled together in one step.
semantic_inventory:
  - claim_key: CLAIM-2FB8E62D8B8ACF6F
    claim_text: Unaccounted orders for the same instrument on one account are settled together in one step
    role: descriptive
    status: missing
    span:
      start: 0
      end: 90
    subjects:
      - execution.unaccounted_orders_of_one_instrument
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0d45753a614343c8d14a11395278f94721a0d2668f600dd0ecdbb8d8a432f492
logic_claims:
  - CLAIM-2FB8E62D8B8ACF6F
id: REQ-decision-d292-2-unaccounted-orders-settled-together
type: req
---
Unaccounted orders for the same instrument on one account are settled together in one step.

## Context

Reason not stated beyond the decision's own text.

## Source

> Unaccounted orders for the same instrument on one account are settled together in one step, since a buy and a sale could each hide the other's fill.

docs/DESIGN.md, D-292.