---
title: A transaction that may be an intent's order is held for the owner
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of an open order's instrument and side, dated on or after the first day the order can have been placed on, that is no order's fill by itself is neither a fill nor the owner's own trade until the owner answers whether it is that order's.
rationale: The owner may have placed the order and forgotten to mark it, or traded for themselves. It may be a part, have more units, be in another currency or be priced past the limit. Booking any on a guess would be wrong, and the fief isn't suspended for a question.
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:43:54.786Z'
semantic_inventory:
  - claim_key: CLAIM-C454F2A7B44C9A07
    claim_text: A transaction of an open order's instrument and side, dated on or after the first day the order can have been placed on, that is no order's fill by itself is neither a fill nor the owner's own trade until the owner answers whether it is that order's
    role: descriptive
    status: missing
    span:
      start: 0
      end: 249
    subjects:
      - execution.hand_held_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: daf4019ab32da5d4050465d5351dab3b0496ecb1d909ef852df4ea9b37fdbe4f
logic_claims:
  - CLAIM-C454F2A7B44C9A07
id: REQ-execution-hand-held
type: req
---
A transaction of an open order's instrument and side, dated on or after the first day the order can have been placed on, that is no order's fill by itself is neither a fill nor the owner's own trade until the owner answers whether it is that order's.

## Context

The owner may have placed the order and forgotten to mark it, or traded for themselves. It may be a part, have more units, be in another currency or be priced past the limit. Booking any on a guess would be wrong, and the fief isn't suspended for a question.

## Source

> A transaction that fits a waiting intent's account, instrument and side in any other way, such as a part of its quantity or one that arrives before the owner has marked the intent, is held, and an attention item (D-130) asks the owner whether it is that intent's. If it is, the intent counts as placed and the transaction is booked as its fill, a partial one where it is a part of the quantity (D-249); if it isn't, it is booked as the owner's own trade.

docs/DESIGN.md, D-291, with the coordinator session's rulings of 2026-12-26.