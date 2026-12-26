---
title: A transaction like a lost one fills nothing by itself
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: While a matched transaction is missing from the import, a new one of the same instrument, side, quantity and day fills nothing until the owner answers whether it is the lost one.
rationale: The same trade can come back under another source or ID. Matching it anew would give a fief units the account doesn't have.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:20.521Z'
semantic_inventory:
  - claim_key: CLAIM-A06B785A1FB6B1DE
    claim_text: While a matched transaction is missing from the import, a new one of the same instrument, side, quantity and day fills nothing until the owner answers whether it is the lost one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 177
    subjects:
      - execution.hand_returned_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7d1e599dceea685122a38390f1e85c5d6f991e84e677784bb50ab2cb70b2e28d
logic_claims:
  - CLAIM-A06B785A1FB6B1DE
id: REQ-execution-hand-returned
type: req
---
While a matched transaction is missing from the import, a new one of the same instrument, side, quantity and day fills nothing until the owner answers whether it is the lost one.

## Context

The same trade can come back under another source or ID. Matching it anew would give a fief units the account doesn't have.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.