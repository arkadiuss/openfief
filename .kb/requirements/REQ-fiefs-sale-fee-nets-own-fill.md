---
title: A sale's fill is booked whole, its fee paid from the exit-fee reserve then the sale's own reservation, and a fee past both is past_fee_schedule or past_reservation
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-13
  - proposal:P-25
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:31:17.917Z'
semantic_text: A sale's fill is one record of its quantity, price and fee, booked whole; its fee is paid from the exit-fee reserve the sale claimed first and then from the sale's own reservation; a fee past both raises past_fee_schedule, the broker charging past the schedule, when it is more than the fee schedule's fee for the fill's units at the fill's price, and raises past_reservation, the agent reserving too little, otherwise; a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 19d45dff7870ae9e52651797d00dae05f4caff83b0008374e88e30638965eab6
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
  - claim_key: CLAIM-42910FEEF9DF234F
    claim_text: a fee past both raises past_fee_schedule, the broker charging past the schedule, when it is more than the fee schedule's fee for the fill's units at the fill's price, and raises past_reservation, the agent reserving too little, otherwise
    role: normative
    status: ontology_gap
    span:
      start: 181
      end: 418
    subjects:
      - fiefs.sale_fill_fee
  - claim_key: CLAIM-47DDED059B6F3371
    claim_text: a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one
    role: descriptive
    status: missing
    span:
      start: 420
      end: 541
    subjects:
      - fiefs.sale_fill_fee
logic_claims:
  - CLAIM-B4105C6DC1834075
  - CLAIM-DAD597427089A19B
  - CLAIM-42910FEEF9DF234F
  - CLAIM-47DDED059B6F3371
rationale: Reason not stated
id: REQ-fiefs-sale-fee-nets-own-fill
type: req
---
A sale's fill is one record of its quantity, price and fee, booked whole; its fee is paid from the exit-fee reserve the sale claimed first and then from the sale's own reservation; a fee past both raises past_fee_schedule, the broker charging past the schedule, when it is more than the fee schedule's fee for the fill's units at the fill's price, and raises past_reservation, the agent reserving too little, otherwise; a lease breach is judged on the fill's net effect only, and no transient step between its fee and its proceeds raises one.

## Context

Reason not stated

## Source

> A fee above both, because the broker charged more than the schedule, raises a new breach kind, past_fee_schedule, mapped to reconciliation_mismatch. A fee above only what the agent reserved stays past_reservation, lease_breach. The split must be distinguishable and documented.
>
> Breaches are judged on fills. Each fill is booked whole.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.
