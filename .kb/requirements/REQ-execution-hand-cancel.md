---
title: The owner cancels a marked order
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The owner can cancel an order marked as placed until a transaction is its fill, and that releases its reservation.
rationale: A transaction imported after that is the owner's own trade, which they are warned of.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:40:13.051Z'
semantic_inventory:
  - claim_key: CLAIM-4F9DDE163C832F04
    claim_text: The owner can cancel an order marked as placed until a transaction is its fill, and that releases its reservation
    role: descriptive
    status: missing
    span:
      start: 0
      end: 113
    subjects:
      - execution.hand_cancellation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2291764355fd2c127b1330882b417d67f47fc00773b0844d129dfec985bd65bf
logic_claims:
  - CLAIM-4F9DDE163C832F04
id: REQ-execution-hand-cancel
type: req
---
The owner can cancel an order marked as placed until a transaction is its fill, and that releases its reservation.

## Context

A transaction imported after that is the owner's own trade, which they are warned of.

## Source

> A transaction that matches no waiting intent is the owner's own trade, booked outside any fief; it suspends a fief only by leaving it short (D-281). The owner can cancel a waiting intent, which releases its reservation.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.