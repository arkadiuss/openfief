---
title: A transaction like a lost one fills nothing by itself
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: While units of a matched transaction are missing from the import, a new one of the same instrument and side with no more units, dated within five days of it, fills nothing until the owner answers whether it is the lost one.
rationale: The same trade can come back under another source, ID or day, or in other parts. Matching it anew would give a fief units the account doesn't have.
origin:
  kind: agent
  ref: Coordinator session's review of the orders placed by hand, 2026-12-26
  recorded_at: '2026-12-26T02:25:31.136Z'
semantic_inventory:
  - claim_key: CLAIM-2D8D0D208750C9C0
    claim_text: While units of a matched transaction are missing from the import, a new one of the same instrument and side with no more units, dated within five days of it, fills nothing until the owner answers whether it is the lost one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 222
    subjects:
      - execution.hand_returned_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 73e7450a246f4a17a2c554a0db965c5a5501082f23ab84d116acbcb51b4c0784
logic_claims:
  - CLAIM-2D8D0D208750C9C0
id: REQ-execution-hand-returned
type: req
---
While units of a matched transaction are missing from the import, a new one of the same instrument and side with no more units, dated within five days of it, fills nothing until the owner answers whether it is the lost one.

## Context

The same trade can come back under another source, ID or day, or in other parts. Matching it anew would give a fief units the account doesn't have.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-26.