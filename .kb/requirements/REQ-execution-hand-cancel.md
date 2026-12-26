---
title: The owner cancels a marked order
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The owner can cancel an order marked as placed, or what is left of one filled in part, and that releases what is still reserved for it.
rationale: A transaction imported after that is the owner's own trade, which they are warned of. An order whose fill isn't booked yet, or that is filled, isn't cancelled.
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:43:59.364Z'
semantic_inventory:
  - claim_key: CLAIM-11B3934C28392DFC
    claim_text: The owner can cancel an order marked as placed, or what is left of one filled in part, and that releases what is still reserved for it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 134
    subjects:
      - execution.hand_cancellation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f754f81816b85f080ca3725f62a2b1746edf2f9f481d9cf590b2f040198ac418
logic_claims:
  - CLAIM-11B3934C28392DFC
id: REQ-execution-hand-cancel
type: req
---
The owner can cancel an order marked as placed, or what is left of one filled in part, and that releases what is still reserved for it.

## Context

A transaction imported after that is the owner's own trade, which they are warned of. An order whose fill isn't booked yet, or that is filled, isn't cancelled.

## Source

> A transaction that fits a waiting intent's account, instrument and side in any other way, such as a part of its quantity or one that arrives before the owner has marked the intent, is held, and an attention item (D-130) asks the owner whether it is that intent's. If it is, the intent counts as placed and the transaction is booked as its fill, a partial one where it is a part of the quantity (D-249); if it isn't, it is booked as the owner's own trade.

docs/DESIGN.md, D-291, with the coordinator session's rulings of 2026-12-26.