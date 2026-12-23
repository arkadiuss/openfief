---
title: A sale's fill is one record whose fee nets against its own proceeds, its reserved fee covering it, and a lease breach is judged on its net effect only
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:52.585Z'
semantic_text: A sale's fill is one record of its quantity, price and fee, booked at once, and its fee nets against that fill's own proceeds; the sale's reserved fee covers the fee, and any excess over the reserved fee nets against the same fill's proceeds; a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 66b093cdd9a82da23092972d241e582d24adaa081f3070284257706503a0be62
semantic_inventory:
  - claim_key: CLAIM-273EDC6B638448BD
    claim_text: A sale's fill is one record of its quantity, price and fee, booked at once, and its fee nets against that fill's own proceeds
    role: descriptive
    status: missing
    span:
      start: 0
      end: 125
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-6BE6DC1191C2C6CD
    claim_text: the sale's reserved fee covers the fee, and any excess over the reserved fee nets against the same fill's proceeds
    role: descriptive
    status: missing
    span:
      start: 127
      end: 241
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-47DDED059B6F3371
    claim_text: a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one
    role: descriptive
    status: missing
    span:
      start: 243
      end: 364
    subjects:
      - fiefs.sale_fill_fee
logic_claims:
  - CLAIM-273EDC6B638448BD
  - CLAIM-6BE6DC1191C2C6CD
  - CLAIM-47DDED059B6F3371
rationale: Reason not stated
id: REQ-fiefs-sale-fee-nets-own-fill
type: req
---
A sale's fill is one record of its quantity, price and fee, booked at once, and its fee nets against that fill's own proceeds; the sale's reserved fee covers the fee, and any excess over the reserved fee nets against the same fill's proceeds; a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session ruled on the implementer's questions about it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the ruling's own text.

## Source

> The fee on a partial sell fill nets against that fill's own proceeds. A fill is one record (quantity, price, fee), booked atomically, and a breach is judged on the fill's net effect only. The sell's reserved fee covers the fee; any excess over the reserved fee nets against the same fill's proceeds. No breach on a transient intermediate step.

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.
