---
title: A marked order's missing transaction is told by the import's days
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The owner is told that a marked order has no transaction once the account has a transaction or a balance assertion dated on or after the fifth day from the placing.
rationale: The owner may import a file weeks later, so the time that passed says nothing. The reservation stays until they cancel the order or its transaction comes.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:55.396Z'
semantic_inventory:
  - claim_key: CLAIM-BC3CD9CBFC6EA35C
    claim_text: The owner is told that a marked order has no transaction once the account has a transaction or a balance assertion dated on or after the fifth day from the placing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 163
    subjects:
      - execution.hand_missing_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8044942f10105991fb87ff37a5369b44d4db590500ed22e582b77b8a6ba00787
logic_claims:
  - CLAIM-BC3CD9CBFC6EA35C
id: REQ-execution-hand-missing
type: req
---
The owner is told that a marked order has no transaction once the account has a transaction or a balance assertion dated on or after the fifth day from the placing.

## Context

The owner may import a file weeks later, so the time that passed says nothing. The reservation stays until they cancel the order or its transaction comes.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.