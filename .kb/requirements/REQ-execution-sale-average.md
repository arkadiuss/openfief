---
title: A sale nobody booked explains no more than its average price
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: A sale whose fill nobody booked explains no more cash than the broker's average price for it, where the broker reports one.
rationale: A sale of two units would else hide a deposit of any size, and the cash would then look short once the sale is booked.
origin:
  kind: agent
  ref: Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24
  recorded_at: '2026-12-24T21:37:02.622Z'
semantic_inventory:
  - claim_key: CLAIM-05B382BF06CC49BD
    claim_text: A sale whose fill nobody booked explains no more cash than the broker's average price for it, where the broker reports one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 122
    subjects:
      - execution.unbooked_sale_proceeds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 63c39f980071c5d50df15367ce1fbdd40f5d276b793473230f05e2406ee2ade6
logic_claims:
  - CLAIM-05B382BF06CC49BD
id: REQ-execution-sale-average
type: req
---
A sale whose fill nobody booked explains no more cash than the broker's average price for it, where the broker reports one.

## Context

A sale of two units would else hide a deposit of any size, and the cash would then look short once the sale is booked.

## Source



Decisions D-247 and D-281 in section 4 of docs/DESIGN.md, and Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24