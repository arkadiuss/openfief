---
title: A transaction that may be a part of an order is held
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of fewer units than a marked order, which it otherwise fits, is held while it isn't certain which transactions make up the order, and named when the owner is told that the order has no transaction.
rationale: Only the parts of one day that make up exactly the order are its fill. Without the hold a part would fill another order of its size.
origin:
  kind: agent
  ref: Coordinator session's brief for orders placed by hand that are filled in parts, 2026-12-26
  recorded_at: '2026-12-26T01:43:49.816Z'
semantic_inventory:
  - claim_key: CLAIM-A15B707783FC984E
    claim_text: A transaction of fewer units than a marked order, which it otherwise fits, is held while it isn't certain which transactions make up the order, and named when the owner is told that the order has no transaction
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 210
    subjects:
      - execution.hand_part_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cef4e8b8ceaad15466ab32ae5ace22ca22fa26c17a36f931fad67e753b85e726
logic_claims:
  - CLAIM-A15B707783FC984E
id: REQ-execution-hand-part
type: req
---
A transaction of fewer units than a marked order, which it otherwise fits, is held while it isn't certain which transactions make up the order, and named when the owner is told that the order has no transaction.

## Context

Only the parts of one day that make up exactly the order are its fill. Without the hold a part would fill another order of its size.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the author's answer of 2026-12-25 on orders filled in parts.