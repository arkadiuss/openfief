---
title: A part of an order is booked once the owner says it is one
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of fewer units than an order placed by hand that the owner says is of it is booked as a partial fill, and what is left of the order keeps its reservation and is matched as an order is.
rationale: Institutions fill an order in parts, on one day or on several. Which transactions belong to it isn't certain, so a part is held and named when the owner is told that the order has no transaction, until they answer.
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26 on a transaction that is a part of an order placed by hand, and the coordinator session's ruling that every other way of fitting is held
  recorded_at: '2026-12-26T14:43:49.804Z'
semantic_inventory:
  - claim_key: CLAIM-CC7A2B8ACB927CBE
    claim_text: A transaction of fewer units than an order placed by hand that the owner says is of it is booked as a partial fill, and what is left of the order keeps its reservation and is matched as an order is
    role: descriptive
    status: missing
    span:
      start: 0
      end: 197
    subjects:
      - execution.hand_part_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 905c7abf62ad62259aaa1a8941c86693fcf9f05b27fd831bfe38c296c3c2f6af
logic_claims:
  - CLAIM-CC7A2B8ACB927CBE
id: REQ-execution-hand-part
type: req
---
A transaction of fewer units than an order placed by hand that the owner says is of it is booked as a partial fill, and what is left of the order keeps its reservation and is matched as an order is.

## Context

Institutions fill an order in parts, on one day or on several. Which transactions belong to it isn't certain, so a part is held and named when the owner is told that the order has no transaction, until they answer.

## Source

> A transaction that fits a waiting intent's account, instrument and side in any other way, such as a part of its quantity or one that arrives before the owner has marked the intent, is held, and an attention item (D-130) asks the owner whether it is that intent's. If it is, the intent counts as placed and the transaction is booked as its fill, a partial one where it is a part of the quantity (D-249); if it isn't, it is booked as the owner's own trade.

docs/DESIGN.md, D-291, with the coordinator session's rulings of 2026-12-26.