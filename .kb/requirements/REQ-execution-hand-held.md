---
title: A transaction that fits a waiting intent is held for the owner
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of the import that is no marked order's fill and fits an intent still waiting for the owner is neither a fill nor the owner's own trade until the owner answers whether it is that intent's order.
rationale: The owner may have placed the order and forgotten to mark it, or traded for themselves. Booking either on a guess would be wrong, and the fief isn't suspended for a question.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:49.733Z'
semantic_inventory:
  - claim_key: CLAIM-85027072560D8C28
    claim_text: A transaction of the import that is no marked order's fill and fits an intent still waiting for the owner is neither a fill nor the owner's own trade until the owner answers whether it is that intent's order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 207
    subjects:
      - execution.hand_held_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 67922b36783f5bc28cd4c34e69e9a733d78e8d48c3466b2f35717b50a1e0ceb1
logic_claims:
  - CLAIM-85027072560D8C28
id: REQ-execution-hand-held
type: req
---
A transaction of the import that is no marked order's fill and fits an intent still waiting for the owner is neither a fill nor the owner's own trade until the owner answers whether it is that intent's order.

## Context

The owner may have placed the order and forgotten to mark it, or traded for themselves. Booking either on a guess would be wrong, and the fief isn't suspended for a question.

## Source

> A transaction that matches no waiting intent is the owner's own trade, booked outside any fief; it suspends a fief only by leaving it short (D-281). The owner can cancel a waiting intent, which releases its reservation.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.