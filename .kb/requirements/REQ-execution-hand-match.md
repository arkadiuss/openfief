---
title: An imported transaction is a marked order's fill
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The transaction of the import that has the instrument, the side and the exact quantity of an order marked as placed, and is dated from the day of the placing to the fifth calendar day after it, is the order's fill.
rationale: Both days are plain dates. Of several marked orders the one marked first takes the transaction, and of several transactions an order takes the earliest. A transaction imported before the marking fits as well.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:39:43.616Z'
semantic_inventory:
  - claim_key: CLAIM-A3AE569A3E07AF38
    claim_text: The transaction of the import that has the instrument, the side and the exact quantity of an order marked as placed, and is dated from the day of the placing to the fifth calendar day after it, is the order's fill
    role: descriptive
    status: missing
    span:
      start: 0
      end: 213
    subjects:
      - execution.hand_fill
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6c9d3056f032450a55146c2e56f2a9edabe2a0d0cdb3201c3ab14419b9ea5917
logic_claims:
  - CLAIM-A3AE569A3E07AF38
id: REQ-execution-hand-match
type: req
---
The transaction of the import that has the instrument, the side and the exact quantity of an order marked as placed, and is dated from the day of the placing to the fifth calendar day after it, is the order's fill.

## Context

Both days are plain dates. Of several marked orders the one marked first takes the transaction, and of several transactions an order takes the earliest. A transaction imported before the marking fits as well.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.