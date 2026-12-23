---
title: 'A sale''''''''s fill is booked whole and judged on its net effect: its fee is paid from the exit-fee reserve, the sale''''''''s own reservation and what it brought above its limit'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:22.798Z'
semantic_text: A sale's fill is one record of its quantity, price and fee, booked whole; its fee is paid from the exit-fee reserve the sale claimed first and then from the sale's own reservation; a fill is judged on its net effect, its proceeds less its fee, so what it brought above its limit pays what its fee is beyond both, and a sale filled above its limit, its complete exit included, raises no breach for the larger fee its price charges; what the fee is beyond all three breaches by the rule every fill's fee follows; no transient step between its fee and its proceeds raises a breach.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d7d458c8c7c80f8b00ddf63c51e2562e84f9966aa19f0a903ea820ee67d52efc
semantic_inventory:
  - claim_key: CLAIM-B4105C6DC1834075
    claim_text: A sale's fill is one record of its quantity, price and fee, booked whole
    role: descriptive
    status: missing
    span:
      start: 0
      end: 72
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-DAD597427089A19B
    claim_text: its fee is paid from the exit-fee reserve the sale claimed first and then from the sale's own reservation
    role: descriptive
    status: missing
    span:
      start: 74
      end: 179
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-C3B5105237CE9EDE
    claim_text: a fill is judged on its net effect, its proceeds less its fee, so what it brought above its limit pays what its fee is beyond both, and a sale filled above its limit, its complete exit included, raises no breach for the larger fee its price charges
    role: descriptive
    status: missing
    span:
      start: 181
      end: 429
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-85A98DE3775CECB0
    claim_text: what the fee is beyond all three breaches by the rule every fill's fee follows
    role: descriptive
    status: missing
    span:
      start: 431
      end: 509
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-0184A264919EA577
    claim_text: no transient step between its fee and its proceeds raises a breach
    role: descriptive
    status: missing
    span:
      start: 511
      end: 577
    subjects:
      - fiefs.sale_fill_fee
logic_claims:
  - CLAIM-B4105C6DC1834075
  - CLAIM-DAD597427089A19B
  - CLAIM-C3B5105237CE9EDE
  - CLAIM-85A98DE3775CECB0
  - CLAIM-0184A264919EA577
rationale: A fill is judged on its net effect, proceeds minus fee, so a sell filled above its limit can only lower usage.
id: REQ-fiefs-sale-fee-nets-own-fill
type: req
---
A sale's fill is one record of its quantity, price and fee, booked whole; its fee is paid from the exit-fee reserve the sale claimed first and then from the sale's own reservation; a fill is judged on its net effect, its proceeds less its fee, so what it brought above its limit pays what its fee is beyond both, and a sale filled above its limit, its complete exit included, raises no breach for the larger fee its price charges; what the fee is beyond all three breaches by the rule every fill's fee follows; no transient step between its fee and its proceeds raises a breach.

## Source

> A complete exit with a percentage fee filled above its limit raises no breach. A fill is judged on its net effect (proceeds minus fee), so a sell filled above its limit can only lower usage.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

Earlier, from the design session's ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23:

> A fee above both, because the broker charged more than the schedule, raises a new breach kind, past_fee_schedule, mapped to reconciliation_mismatch. A fee above only what the agent reserved stays past_reservation, lease_breach. The split must be distinguishable and documented.
>
> Breaches are judged on fills. Each fill is booked whole.

## Context

A fill is judged on its net effect, proceeds minus fee, so a sell filled above its limit can only lower usage.
