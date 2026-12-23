---
title: A confirmed cancel's release keeps the order's whole reserved fee until every confirmed fill is booked, never recomputed down
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-13
  - proposal:P-25
semantic_text: Releasing what a confirmed cancel left unfilled of an order keeps the order's whole reserved fee, the agent's estimate included where it is higher than the fee schedule's, until every fill the cancel confirmed is booked; it never recomputes the fee down mid-flight, not even to the fee schedule's fee for the units still to be reported; releasing the reservation once those fills are booked gives back the rest, a sale's unspent exit-fee reserve going back to the holding whole.
semantic_inventory:
  - claim_key: CLAIM-255A08442C17727F
    claim_text: Releasing what a confirmed cancel left unfilled of an order keeps the order's whole reserved fee, the agent's estimate included where it is higher than the fee schedule's, until every fill the cancel confirmed is booked
    role: descriptive
    status: missing
    span:
      start: 0
      end: 219
    subjects:
      - fiefs.unfilled_fee_hold
  - claim_key: CLAIM-A7E0181F1909DCFF
    claim_text: it never recomputes the fee down mid-flight, not even to the fee schedule's fee for the units still to be reported
    role: descriptive
    status: missing
    span:
      start: 221
      end: 335
    subjects:
      - fiefs.unfilled_fee_hold
  - claim_key: CLAIM-4D634A002B385CE1
    claim_text: releasing the reservation once those fills are booked gives back the rest, a sale's unspent exit-fee reserve going back to the holding whole
    role: descriptive
    status: missing
    span:
      start: 337
      end: 477
    subjects:
      - fiefs.unfilled_fee_hold
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c1845ca2b7db90c4d0410b03ed24aae6287aaf2986901259b387eb5e5b950e40
logic_claims:
  - CLAIM-255A08442C17727F
  - CLAIM-A7E0181F1909DCFF
  - CLAIM-4D634A002B385CE1
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:17.894Z'
rationale: Minimum fees aren't linear.
id: REQ-fiefs-unfilled-keeps-whole-fee
type: req
---
Releasing what a confirmed cancel left unfilled of an order keeps the order's whole reserved fee, the agent's estimate included where it is higher than the fee schedule's, until every fill the cancel confirmed is booked; it never recomputes the fee down mid-flight, not even to the fee schedule's fee for the units still to be reported; releasing the reservation once those fills are booked gives back the rest, a sale's unspent exit-fee reserve going back to the holding whole.

## Source

> ReleaseUnfilled holds the order's whole reserved fee (the agent's higher estimate included) until every confirmed fill is booked, then releases the rest. Don't recompute it down mid-flight, not even to the schedule, because minimum fees aren't linear.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

## Context

Minimum fees aren't linear.
