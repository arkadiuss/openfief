---
title: A transaction that may be a part of an order is held
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of fewer units than a marked order, which it otherwise fits, is held and named when the owner is told that the order has no transaction.
rationale: The quantity has to match (D-291), so parts are not added up. Without the hold a part would fill another order of its size.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:40.365Z'
semantic_inventory:
  - claim_key: CLAIM-6A683133F9CA1AA4
    claim_text: A transaction of fewer units than a marked order, which it otherwise fits, is held and named when the owner is told that the order has no transaction
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 149
    subjects:
      - execution.hand_part_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b9b0c3fe635136de347345f671ad335f43717543de257989e0123cfa8da5bb1
logic_claims:
  - CLAIM-6A683133F9CA1AA4
id: REQ-execution-hand-part
type: req
---
A transaction of fewer units than a marked order, which it otherwise fits, is held and named when the owner is told that the order has no transaction.

## Context

The quantity has to match (D-291), so parts are not added up. Without the hold a part would fill another order of its size.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.